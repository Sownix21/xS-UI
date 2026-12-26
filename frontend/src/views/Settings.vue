<template>
  <v-card :loading="loading">
    <v-tabs
      v-model="tab"
      color="primary"
      align-tabs="center"
      show-arrows
    >
      <v-tab value="t1">
        {{ $t('setting.interface') }}
      </v-tab>
      <v-tab value="t2">
        {{ $t('setting.sub') }}
      </v-tab>
      <v-tab value="t3">
        {{ $t('setting.jsonSub') }}
      </v-tab>
      <v-tab value="t4">
        {{ $t('setting.clashSub') }}
      </v-tab>
      <v-tab value="apps">
        {{ $t('release.appCenter') }}
      </v-tab>
      <v-tab value="telegram">
        {{ $t('telegram.title') }}
      </v-tab>
      <v-tab value="payments">
        xS-Pay
      </v-tab>
    </v-tabs>
    <v-card-text>
      <v-row
        v-if="!['apps','telegram','payments'].includes(tab)"
        align="center"
        justify="center"
        style="margin-bottom: 10px;"
      >
        <v-col cols="auto">
          <v-btn
            color="primary"
            :loading="loading"
            :disabled="loading || !originalListener || !stateChange"
            @click="save"
          >
            {{ $t('actions.save') }}
          </v-btn>
        </v-col>
        <v-col cols="auto">
          <v-btn
            variant="outlined"
            color="warning"
            :loading="loading"
            :disabled="loading || !originalListener || stateChange"
            @click="restartApp"
          >
            {{ $t('actions.restartApp') }}
          </v-btn>
        </v-col>
        <!-- The core cannot be held down any other way: a plain stop is undone by
           the watchdog within five seconds. -->
        <v-col cols="auto">
          <v-btn
            variant="outlined"
            :color="maintenance ? 'success' : 'error'"
            :loading="loading"
            :disabled="loading || !originalListener || stateChange"
            @click="toggleMaintenance"
          >
            {{ maintenance ? $t('actions.startCore') : $t('actions.stopCore') }}
          </v-btn>
        </v-col>
      </v-row>
      <v-alert
        v-if="trial?.id"
        type="warning"
        variant="tonal"
        class="mb-4"
      >
        {{ $t('setting.listenerDeadline', { time: new Date(trial.expiresAt * 1000).toLocaleTimeString() }) }}
        <v-btn @click="confirmTrial">
          {{ $t('setting.keepAddress') }}
        </v-btn>
      </v-alert>
      <v-alert
        v-if="maintenance"
        type="warning"
        variant="tonal"
        density="compact"
        class="mb-4"
        :text="$t('setting.maintenanceOnHint')"
      />
      <v-window v-model="tab">
        <v-window-item value="t1">
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webListen"
                :label="$t('setting.addr')"
                :hint="$t('setting.listenHint')"
                persistent-hint
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="webPort"
                min="1"
                type="number"
                :label="$t('setting.port')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webPath"
                :label="$t('setting.webPath')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webDomain"
                :label="$t('setting.domain')"
                :hint="$t('setting.domainHint')"
                persistent-hint
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webKeyFile"
                :label="$t('setting.sslKey')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webCertFile"
                :label="$t('setting.sslCert')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.webURI"
                :label="$t('setting.webUri')"
                hide-details
              />
            </v-col>
            <v-col cols="12">
              <v-text-field
                v-model="settings.trustedProxies"
                :label="$t('setting.trustedProxies')"
                :hint="$t('setting.trustedProxiesHint')"
                persistent-hint
                placeholder="127.0.0.0/8,::1/128"
                dir="ltr"
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="sessionMaxAge"
                type="number"
                min="0"
                :label="$t('setting.sessionAge')"
                :suffix="$t('date.m')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="trafficAge"
                type="number"
                min="0"
                :label="$t('setting.trafficAge')"
                :suffix="$t('date.d')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="statsBucketSeconds"
                type="number"
                min="1"
                :label="$t('setting.statsBucketSeconds')"
                :suffix="$t('date.s')"
                hide-details
              >
                <template #append>
                  <HelpTip :text="$t('setting.statsBucketSecondsHint')" />
                </template>
              </v-text-field>
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.timeLocation"
                :label="$t('setting.timeLoc')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.globalReset"
                :label="$t('setting.globalReset')"
                hide-details
                placeholder="0 0 1 * *"
              >
                <template #append>
                  <HelpTip :text="$t('setting.globalResetHint')" />
                </template>
              </v-text-field>
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="changesLog"
                color="primary"
                :label="$t('setting.changesLog')"
                hide-details
              >
                <template #append>
                  <HelpTip :text="$t('setting.changesLogHint')" />
                </template>
              </v-switch>
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="changesAge"
                type="number"
                min="0"
                :disabled="!changesLog"
                :label="$t('setting.changesAge')"
                :suffix="$t('date.d')"
                hide-details
              >
                <template #append>
                  <HelpTip :text="$t('setting.changesAgeHint')" />
                </template>
              </v-text-field>
            </v-col>
          </v-row>
        </v-window-item>

        <v-window-item value="t2">
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subEncode"
                color="primary"
                :label="$t('setting.subEncode')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subShowInfo"
                color="primary"
                :label="$t('setting.subInfo')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-switch
                v-model="subRemarkPrefix"
                color="primary"
                :label="$t('setting.subRemarkPrefix')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row align="center">
            <v-col
              cols="12"
              md="4"
              class="d-flex align-center ga-2"
            >
              <v-switch
                v-model="settings.subPulseOrder"
                true-value="true"
                false-value="false"
                color="primary"
                :label="$t('setting.subPulseOrder')"
                hide-details
              />
              <HelpTip :text="$t('setting.subPulseHelp')" />
            </v-col>
            <v-col cols="12">
              <NodeNames
                v-model="settings.subNames"
                :prefix="subRemarkPrefix"
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subListen"
                :label="$t('setting.addr')"
                :hint="$t('setting.listenHint')"
                persistent-hint
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="subPort"
                type="number"
                min="1"
                :label="$t('setting.port')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subKeyFile"
                :label="$t('setting.sslKey')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subCertFile"
                :label="$t('setting.sslCert')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subDomain"
                :label="$t('setting.domain')"
                :hint="$t('setting.domainHint')"
                persistent-hint
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subPath"
                :label="$t('setting.path')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model.number="subUpdates"
                type="number"
                min="0"
                :label="$t('setting.update')"
                hide-details
              />
            </v-col>
            <v-col
              cols="12"
              sm="6"
              md="4"
            >
              <v-text-field
                v-model="settings.subURI"
                :label="$t('setting.subUri')"
                hide-details
              />
            </v-col>
          </v-row>
          <v-row>
            <v-col
              cols="12"
              md="8"
            >
              <v-textarea
                v-model="settings.subCustomHeaders"
                :label="$t('setting.subCustomHeaders')"
                :placeholder="'announce: Hello!\nannounce-url: https://example.com/'"
                auto-grow
                rows="3"
                hide-details
              >
                <template #append>
                  <HelpTip :text="$t('setting.subCustomHeadersHint')" />
                </template>
              </v-textarea>
            </v-col>
          </v-row>
        </v-window-item>

        <v-window-item value="t3">
          <SubJsonExtVue :settings="settings" />
        </v-window-item>

        <v-window-item value="t4">
          <SubClashExtVue :settings="settings" />
        </v-window-item>
        <v-window-item value="payments">
          <PaymentSettings v-if="tab === 'payments'" />
        </v-window-item>
        <v-window-item value="apps">
          <AppCenterSettings v-if="tab==='apps'" />
        </v-window-item>
        <v-window-item value="telegram">
          <section
            class="dashboard-presets"
            aria-labelledby="preset-title"
          >
            <h3 id="preset-title">
              {{ $t('telegram.presets') }}
            </h3>
            <div class="preset-options">
              <label
                v-for="preset in dashboardPresets"
                :key="preset.id"
                class="preset-choice"
              >
                <input
                  v-model="settings.subDashboardTheme"
                  type="radio"
                  name="dashboard-theme"
                  :value="preset.id"
                >
                <span
                  class="preset-swatch"
                  :style="{ background: preset.swatch }"
                  aria-hidden="true"
                />
                <span>{{ preset.name }}</span>
              </label>
            </div>
            <v-btn
              color="primary"
              variant="tonal"
              :loading="loading"
              :disabled="loading || !originalListener || settings.subDashboardTheme === oldSettings.subDashboardTheme"
              @click="savePreset"
            >
              {{ $t('telegram.applyPreset') }}
            </v-btn>
          </section>
          <TelegramSettings v-if="tab === 'telegram'" />
          <AlertSettings v-if="tab === 'telegram'" />
        </v-window-item>
      </v-window>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
import NodeNames from '@/components/NodeNames.vue'
import AppCenterSettings from '@/components/AppCenterSettings.vue'
import AlertSettings from '@/components/AlertSettings.vue'
import router from '@/router'
import { watch } from 'vue'
import TelegramSettings from '@/components/TelegramSettings.vue'
import PaymentSettings from '@/components/PaymentSettings.vue'
import { i18n } from '@/locales'
import { computed, onMounted, ref } from 'vue'
import { restartURL } from '@/plugins/restartUrl'
import HttpUtils from '@/plugins/httputil'
import { FindDiff } from '@/plugins/utils'
import SubJsonExtVue from '@/components/SubJsonExt.vue'
import SubClashExtVue from '@/components/SubClashExt.vue'
import { push } from 'notivue'
import Data from '@/store/modules/data'
const tab = ref("t1")
watch(()=>router.currentRoute.value.query.section, section=>{
 if(typeof section==='string' && ['apps','payments','telegram','offers','invoices'].includes(section)){
   tab.value=['offers','invoices'].includes(section)?'payments':section
 }else tab.value='t1'
},{immediate:true})
const loading = ref(false)
let originalListener: PanelSettings
const oldSettings = ref<Record<string, string>>({})

const settings = ref({
	webListen: "",
	webDomain: "",
	webPort: "2095",
	webCertFile: "",
	webKeyFile: "",
  webPath: "/app/",
  webURI: "",
  trustedProxies: "127.0.0.0/8,::1/128",
	sessionMaxAge: "0",
  trafficAge: "30",
  statsBucketSeconds: "60",
	timeLocation: "Asia/Tehran",
  subListen: "",
	subPort: "2096",
	subPath: "/sub/",
	subDomain: "",
	subCertFile: "",
	subKeyFile: "",
	subUpdates: "12",
	subEncode: "true",
	subShowInfo: "false",
	subRemarkPrefix: "true",
  subPulseOrder: "false",
  subNames: "",
	subURI: "",
	subCustomHeaders: "",
  subDashboardTheme: "glass",
  subJsonExt: "",
  subClashExt: "",
  subClashNoDefGrp: "false",
  subClashSprtAll: "false",
  subClashUdp: "false",
  globalReset: "",
  changesLog: "true",
  changesAge: "0",
})

// The panel settings, exactly as the block above spells them out.
type PanelSettings = typeof settings.value

const trial = ref<{ id: string; expiresAt: number }>()
async function confirmTrial() {
  if (!trial.value?.id) return
  const result = await HttpUtils.post('api/confirmListener', { id: trial.value.id })
  if (result.success) trial.value = undefined
}

onMounted(async () => {
  loading.value = true
  try {
    const msg = await HttpUtils.get<PanelSettings>('api/settings', {}, { timeout: 15000 })
    if (msg.success && msg.obj) {
      originalListener = { ...msg.obj }
      setData(msg.obj)
      const pending = await HttpUtils.get<{ id: string; expiresAt: number }>('api/listenerTrial', {})
      if (pending.success) trial.value = pending.obj
    }
  } finally { loading.value = false }
})

const setData = (data: PanelSettings) => {
  settings.value = data
  oldSettings.value = { ...data }
}

const save = async () => {
  loading.value = true
  try {
    const msg = await HttpUtils.post<{ settings: PanelSettings }>('api/save', { object: 'settings', action: 'set', data: JSON.stringify(FindDiff.changed(settings.value, oldSettings.value)) }, { timeout: 45000 })
    if (msg.success) {
      push.success({
        title: i18n.global.t('success'),
        duration: 5000,
        message: i18n.global.t('actions.set') + " " + i18n.global.t('pages.settings')
      })
      setData(msg.obj.settings)
    }
  } finally { loading.value = false }
}

const dashboardPresets = [
  { id: 'glass', name: 'Glass', swatch: 'linear-gradient(135deg,#174537,#83c9a3)' },
  { id: 'liquid', name: 'Liquid Glass', swatch: 'linear-gradient(135deg,#dfe9fa,#849bde,#a389cd)' },
  { id: 'cyberpunk', name: 'Cyberpunk', swatch: 'linear-gradient(130deg,#ffe35b 32%,#221c32 33% 71%,#eb84bd 72%)' },
  { id: 'neon', name: 'Neon', swatch: 'linear-gradient(140deg,#84faeb,#592e79,#db90ff)' },
  { id: 'stealth', name: 'Stealth', swatch: 'linear-gradient(140deg,#141717,#56615b)' },
  { id: 'vintage', name: 'Vintage', swatch: 'linear-gradient(145deg,#fff1ce,#ae805b)' },
  { id: 'technological', name: 'Tech', swatch: 'repeating-linear-gradient(90deg,#153446 0 8px,#70d5ff 9px 10px)' },
  { id: 'coastal', name: 'Coastal', swatch: 'linear-gradient(135deg,#f9f1da,#7bbab6)' },
  { id: 'orbit', name: 'Orbit', swatch: 'linear-gradient(135deg,#080a20 45%,#95f5ff 46%,#484f83)' },
  { id: 'metro', name: 'Metro', swatch: 'linear-gradient(135deg,#faf9f1 45%,#bc2415 46%,#96968d)' },
  { id: 'sakura', name: 'Sakura', swatch: 'linear-gradient(135deg,#fff7f9 45%,#a4275a 46%,#e2b7c8)' },
  { id: 'dune', name: 'Dune', swatch: 'linear-gradient(135deg,#fff3df 45%,#983d13 46%,#e1bb87)' },
  { id: 'arcade', name: 'Arcade', swatch: 'linear-gradient(135deg,#190b31 45%,#85ff80 46%,#ab72ef)' },
  { id: 'blueprint', name: 'Blueprint', swatch: 'linear-gradient(135deg,#123d88 45%,#95ffff 46%,#86bcfd)' },
]

async function savePreset() {
  const theme = settings.value.subDashboardTheme
  loading.value = true
  try {
    const result = await HttpUtils.post('api/save', {
      object: 'settings', action: 'set', data: JSON.stringify({ subDashboardTheme: theme }),
    })
    if (result.success) {
      oldSettings.value.subDashboardTheme = theme
      push.success({ message: i18n.global.t('telegram.presetSaved') })
    }
  } finally { loading.value = false }
}

const maintenance = computed((): boolean => Data().maintenance)

// Stopping the core is deliberate downtime for every user, so it is confirmed
// rather than done on a single click.
const toggleMaintenance = async () => {
  const turningOn = !maintenance.value
  if (turningOn && !confirm(i18n.global.t('setting.maintenanceConfirm'))) return

  loading.value = true
  try {
    const msg = await HttpUtils.post('api/maintenance', { enable: turningOn }, { timeout: 45000 })
    if (msg.success) {
      Data().maintenance = turningOn
      push.success({
        title: i18n.global.t('success'),
        duration: 5000,
        message: i18n.global.t(turningOn ? 'setting.maintenanceOn' : 'setting.maintenanceOff')
      })
    }
  } finally { loading.value = false }
}

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

const restartApp = async () => {
  loading.value = true
  try {
    const url = restartURL(settings.value, originalListener, window.location.href)
    if (originalListener && (['webListen', 'webPort', 'webDomain', 'webPath', 'webCertFile', 'webKeyFile', 'webURI'] as const)
      .some(key => originalListener?.[key] !== settings.value[key]) && !confirm(i18n.global.t('setting.listenerBeforeRestart'))) return
    const msg = await HttpUtils.post('api/restartApp', {}, { timeout: 15000 })
    if (msg.success) {
      await sleep(3500)
      window.location.replace(url)
    }
  } catch (error) {
    push.error({ message: String(error) })
  } finally { loading.value = false }
}

const subEncode = computed({
  get: () => { return settings.value.subEncode == "true" },
  set: (v:boolean) => { settings.value.subEncode = v ? "true" : "false" }
})

const subShowInfo = computed({
  get: () => { return settings.value.subShowInfo == "true" },
  set: (v:boolean) => { settings.value.subShowInfo = v ? "true" : "false" }
})

const subRemarkPrefix = computed({
  get: () => { return settings.value.subRemarkPrefix == "true" },
  set: (v:boolean) => { settings.value.subRemarkPrefix = v ? "true" : "false" }
})

const webPort = computed({
  get: () => { return settings.value.webPort.length>0 ? parseInt(settings.value.webPort) : 2095 },
  set: (v:number) => { settings.value.webPort = v>0 ? v.toString() : "2095" }
})

const sessionMaxAge = computed({
  get: () => { return settings.value.sessionMaxAge.length>0 ? parseInt(settings.value.sessionMaxAge) : 0 },
  set: (v:number) => { settings.value.sessionMaxAge = v>0 ? v.toString() : "0" }
})

const trafficAge = computed({
  get: () => { return settings.value.trafficAge.length>0 ? parseInt(settings.value.trafficAge) : 0 },
  set: (v:number) => { settings.value.trafficAge = v>0 ? v.toString() : "0" }
})

const changesLog = computed({
  get: () => { return settings.value.changesLog != "false" },
  set: (v:boolean) => { settings.value.changesLog = v ? "true" : "false" }
})

const changesAge = computed({
  get: () => { return settings.value.changesAge?.length>0 ? parseInt(settings.value.changesAge) : 0 },
  set: (v:number) => { settings.value.changesAge = v>0 ? Math.floor(v).toString() : "0" }
})

const statsBucketSeconds = computed({
  get: () => { return settings.value.statsBucketSeconds.length>0 ? parseInt(settings.value.statsBucketSeconds) : 60 },
  set: (v:number) => { settings.value.statsBucketSeconds = v>0 ? v.toString() : "60" }
})

const subPort = computed({
  get: () => { return settings.value.subPort.length>0 ? parseInt(settings.value.subPort) : 2096 },
  set: (v:number) => { settings.value.subPort = v>0 ? v.toString() : "2096" }
})

const subUpdates = computed({
  get: () => { return settings.value.subUpdates.length>0 ? parseInt(settings.value.subUpdates) : 12 },
  set: (v:number) => { settings.value.subUpdates = v>0 ? v.toString() : "12" }
})

const stateChange = computed(() => {
  return !FindDiff.deepCompare(settings.value,oldSettings.value)
})
</script>
