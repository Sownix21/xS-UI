<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="90%"
    max-width="500"
  >
    <v-card class="rounded-lg">
      <v-card-title>
        <v-row>
          <v-col>{{ $t('main.backup.title') }} <HelpTip :text="$t('release.backupHint')" /></v-col>
          <v-col cols="auto">
            <v-icon
              :aria-label="$t('actions.close')"
              icon="mdi-close"
              @click="model.visible = false"
            />
          </v-col>
        </v-row>
      </v-card-title>
      <v-divider />
      <v-card-text class="backup-controls">
        <div class="backup-options">
          <v-checkbox
            v-model="exclude"
            value="stats"
            :label="$t('main.backup.exclStats')"
            hide-details
            density="compact"
          />
          <v-checkbox
            v-model="exclude"
            value="changes"
            :label="$t('main.backup.exclChanges')"
            hide-details
            density="compact"
          />
        </div>
        <div class="backup-actions">
          <v-btn
            color="primary"
            @click="backup"
          >
            {{ $t('main.backup.backup') }}
          </v-btn>
          <v-btn
            color="primary"
            :disabled="checking || restoreState === 'uploading' || restoreState === 'restarting'"
            @click="restore"
          >
            {{ $t('main.backup.restore') }}
          </v-btn>
        </div>
        <v-divider />
        <v-progress-linear
          v-if="checking"
          indeterminate
        />
        <v-alert
          v-if="bad"
          type="error"
        >
          {{ $t('ops.invalid') }}
        </v-alert>
        <div v-if="preview">
          <h3>{{ $t('ops.preview') }} · {{ preview.Version }}</h3>
          <div>{{ $t('pages.clients') }} {{ preview.Clients }} · {{ $t('pages.inbounds') }} {{ preview.Inbounds }} · {{ $t('pages.outbounds') }} {{ preview.Outbounds }} · {{ $t('pages.admins') }} {{ preview.Admins }}</div>
          <v-alert
            v-if="preview.Cleared?.length"
            type="warning"
          >
            {{ $t('ops.cert') }}
          </v-alert>
          <p>{{ $t('ops.replace') }}</p>
          <div class="backup-actions">
            <v-btn @click="clearPreview">
              {{ $t('actions.close') }}
            </v-btn>
            <v-btn
              color="warning"
              @click="applyBackup"
            >
              {{ $t('main.backup.restore') }}
            </v-btn>
          </div>
        </div>
        <details @toggle="scheduleLoad">
          <summary>{{ $t('ops.schedule') }} <HelpTip :text="$t('ops.local')" /></summary>
          <div
            v-if="schedule"
            class="option-form d-flex flex-column align-start ga-3 mt-4"
          >
            <OptionFields>
              <div class="option-grid schedule-fields w-100">
                <v-text-field
                  v-model.number="schedule.Hours"
                  type="number"
                  min="0"
                  max="168"
                  :label="$t('ops.interval')"
                  hide-details
                />
                <v-text-field
                  v-model.number="schedule.Days"
                  type="number"
                  min="1"
                  max="365"
                  :label="$t('ops.keep')"
                  hide-details
                />
              </div>
            </OptionFields>
            <small v-if="schedule.Last">{{ $t('ops.last') }} · {{ new Date(schedule.Last*1000).toLocaleString() }}</small>
            <v-btn
              :disabled="saving"
              @click="scheduleSave"
            >
              {{ $t('ops.save') }}
            </v-btn>
            <small
              v-if="saved"
              role="status"
            >{{ $t('ops.saved') }}</small>
          </div>
        </details>
        <v-divider />
        <div>
          <v-btn
            color="primary"
            @click="config"
          >
            {{ $t('main.backup.sbConfig') }}
          </v-btn>
        </div>
        <template v-if="restoreState !== 'idle'">
          <v-divider class="my-3" />
          <div v-if="restoreState === 'uploading' || restoreState === 'restarting'">
            <div class="mb-2">
              {{ $t(restoreState === 'uploading' ? 'main.backup.uploading' : 'main.backup.restarting') }}
            </div>
            <v-progress-linear
              indeterminate
              color="primary"
            />
          </div>
          <v-alert
            v-else-if="restoreState === 'timeout'"
            type="error"
            variant="tonal"
            density="compact"
            :text="$t('main.backup.notBack')"
          />
          <template v-else>
            <v-alert
              type="success"
              variant="tonal"
              density="compact"
              :text="$t('main.backup.restored')"
            />
            <v-alert
              v-if="tlsCleared.length > 0"
              class="mt-2"
              type="warning"
              variant="tonal"
              density="compact"
              :text="$t('main.backup.tlsCleared', { servers: tlsCleared.join(', ') })"
            />
            <v-alert
              v-if="panelMoved"
              class="mt-2"
              type="info"
              variant="tonal"
              density="compact"
              :text="$t('main.backup.moved', { url: panelTarget })"
            />
          </template>
          <v-btn
            v-if="restoreState === 'ready' || restoreState === 'timeout'"
            class="mt-3"
            color="primary"
            :href="panelTarget"
          >
            {{ $t('main.backup.openPanel') }}
          </v-btn>
        </template>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import {operation} from '@/plugins/operations'
import HttpUtils from '@/plugins/httputil'
import { i18n } from '@/locales'
import { panelURL, waitForPanel, type ImportResult } from '@/plugins/panelRestart'

// The dialog handle the parent owns and this modal closes.
interface ModalControl {
  visible: boolean
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const model = defineModel<ModalControl>('control', { required: true })

const props = defineProps<{
  visible: boolean
}>()

const exclude = ref<string[]>(["stats", "changes"])

// A restore walks through these, and the modal stays open to show them: it used
// to close at once and reload a second later, before the panel had even begun
// to restart, so nothing ever said whether the restore worked (#1374).
type RestoreState = 'idle' | 'uploading' | 'restarting' | 'ready' | 'timeout'
const restoreState = ref<RestoreState>('idle')
// Where the panel answers after the restart: this page, or the address the
// backup's settings describe when they moved it.
const panelTarget = ref('')
const panelMoved = ref(false)
// The servers that lost HTTPS because the backup's certificate files are not
// usable here.
const tlsCleared = ref<string[]>([])

watch(() => props.visible, (v) => {
  clearPreview()
  if (v) {
    exclude.value = ["stats", "changes"]
    if (restoreState.value !== 'uploading' && restoreState.value !== 'restarting') {
      restoreState.value = 'idle'
    }
  }
})

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

async function backup() {
  const valid=await HttpUtils.post('api/operations',{Action:'verify'},{headers:{'Content-Type':'application/json'}})
  if(!valid.success)return
  const excludeOption = exclude.value.length>0 ? '?exclude=' +exclude.value.join(',') : ''
  window.location.href = 'api/getdb' + excludeOption
}

function config() {
  window.location.href = 'api/singbox-config'
}

function restore() {
  const fileInput = document.createElement('input')
  fileInput.type = 'file'
  fileInput.accept = '.db'

  fileInput.addEventListener('change', async (event: Event) => {
    const inputElement = event.target as HTMLInputElement
    const dbFile = inputElement.files ? inputElement.files[0] : null

    if (dbFile) {
      const formData = new FormData()
      formData.append('db', dbFile)

      clearPreview()
      checking.value=true
      const id=run
      const r=await HttpUtils.post<Preview>('api/previewdb',formData,{headers:{'Content-Type':'multipart/form-data'}})
      if(id!==run)return
      checking.value=false
      if(!r.success){bad.value=true;return}
      selected=dbFile
      preview.value=r.obj
    }
  })
  fileInput.click()
}
interface Preview{Version:string;Clients:number;Admins:number;Inbounds:number;Outbounds:number;Cleared:string[]}
interface Schedule{Hours:number;Days:number;Last:number}
let run=0,selected:File|undefined
const schedule=ref<Schedule>(),saved=ref(false),saving=ref(false)
const preview=ref<Preview>(),checking=ref(false),bad=ref(false)
async function scheduleLoad(e:Event){
 if((e.target as HTMLDetailsElement).open)schedule.value=await operation<Schedule>('backupSchedule')
}
async function scheduleSave(){
 if(!schedule.value)return
 saving.value=true
 const result=await operation<Schedule>('saveBackupSchedule',{Hours:schedule.value.Hours,Days:schedule.value.Days})
 saving.value=false
 saved.value=!!result
 if(result)schedule.value=result
}
function clearPreview(){
 run++;preview.value=undefined;selected=undefined;bad.value=false;checking.value=false
}
async function applyBackup(){
 if(!selected||!preview.value)return
 const formData=new FormData()
 formData.append('db',selected)
 clearPreview()
      restoreState.value = 'uploading'
      const uploadMsg = await HttpUtils.post<ImportResult>('api/importdb', formData, {
          headers: {
              'Content-Type': 'multipart/form-data',
          },
      })
      if (!uploadMsg.success) {
        // HttpUtils has already shown the server's reason.
        restoreState.value = 'idle'
        return
      }
 await followRestart(uploadMsg.obj)
}
async function followRestart(result: ImportResult | null) {
  const t = i18n.global.t
  const cleared = result?.clearedTls ?? []
  tlsCleared.value = [
    ...(cleared.includes('webCertFile') ? [t('setting.interface')] : []),
    ...(cleared.includes('subCertFile') ? [t('setting.sub')] : []),
  ]
  panelMoved.value = !!(result?.panelMoved && result.panel)
  panelTarget.value = panelMoved.value && result?.panel
    ? panelURL(result.panel, window.location.hostname)
    : window.location.href

  restoreState.value = 'restarting'
  // The server restarts three seconds after it answers; probing earlier would
  // only find the old process still up.
  await sleep(4000)
  if (new URL(panelTarget.value).origin === window.location.origin) {
    if (!await waitForPanel(panelTarget.value)) {
      restoreState.value = 'timeout'
      return
    }
  } else {
    // A new origin cannot be probed from this page, so give the restart time.
    await sleep(3000)
  }
  restoreState.value = 'ready'
  // Nothing to read: carry on to the panel, which asks for a login, since the
  // session secret came with the backup.
  if (!panelMoved.value && tlsCleared.value.length === 0) {
    window.location.replace(panelTarget.value)
  }
}
</script>