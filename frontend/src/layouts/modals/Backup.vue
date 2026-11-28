<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="90%"
    max-width="500"
  >
    <v-card class="rounded-lg">
      <v-card-title>
        <v-row>
          <v-col>{{ $t('main.backup.title') }}</v-col>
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
            @click="restore"
          >
            {{ $t('main.backup.restore') }}
          </v-btn>
        </div>
        <v-divider />
        <div>
          <v-btn
            color="primary"
            @click="config"
          >
            {{ $t('main.backup.sbConfig') }}
          </v-btn>
        </div>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import HttpUtils from '@/plugins/httputil'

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

watch(() => props.visible, (v) => {
  if (v) {
    exclude.value = ["stats", "changes"]
  }
})

function backup() {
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

      model.value.visible = false

      const uploadMsg = await HttpUtils.post('api/importdb', formData, {
          headers: {
              'Content-Type': 'multipart/form-data',
          },
      })

      if (uploadMsg.success) {
        await new Promise(resolve => setTimeout(resolve, 1000))
        location.reload()
      }
    }
  })

  fileInput.click()
}
</script>