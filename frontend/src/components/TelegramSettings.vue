<template>
  <form
    class="telegram-settings"
    @submit.prevent="save"
  >
    <v-switch
      v-model="enabled"
      :label="$t('telegram.enable')"
      color="primary"
      hide-details
    />
    <v-text-field
      v-model="adminId"
      :label="$t('telegram.admin')"
      inputmode="numeric"
      dir="ltr"
      hide-details
    />
    <v-text-field
      v-model="token"
      :label="$t('telegram.token')"
      :hint="hasToken ? $t('telegram.stored') : ''"
      persistent-hint
      type="password"
      autocomplete="new-password"
      dir="ltr"
    />
    <v-text-field
      v-model="webPanelUrl"
      :label="$t('telegram.webPage')"
      placeholder="https://"
      type="url"
      hide-details
      dir="ltr"
    />
    <div class="telegram-actions">
      <v-btn
        color="primary"
        type="submit"
        :loading="saving"
        :disabled="!loaded"
      >
        {{ $t('actions.save') }}
      </v-btn>
      <span role="status">{{ $t('telegram.states.' + state) }}</span>
    </div>
  </form>
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue'
import HttpUtils from '@/plugins/httputil'

interface Status {
  enabled: boolean
  adminId: string
  hasToken: boolean
  state: string
  webPanelUrl: string
}
const enabled = ref(false)
const adminId = ref('')
const token = ref('')
const webPanelUrl = ref('')
const state = ref('loading')
const hasToken = ref(false)
const saving = ref(false)
const loaded = ref(false)
let timer: ReturnType<typeof setTimeout>
let mounted = true
async function refresh() {
  const msg = await HttpUtils.get<Status>('api/telegram')
  if (!mounted) return
  if (msg.success && msg.obj) {
    if (!loaded.value) {
      enabled.value = msg.obj.enabled
      adminId.value = msg.obj.adminId
      webPanelUrl.value = msg.obj.webPanelUrl
      loaded.value = true
    }
    state.value = msg.obj.state
    hasToken.value = msg.obj.hasToken
  }
  timer = setTimeout(refresh, 4000)
}
async function save() {
  saving.value = true
  try {
    const msg = await HttpUtils.post<Status>('api/telegram', {
      enabled: enabled.value, adminId: adminId.value.trim(), token: token.value.trim(), webPanelUrl: webPanelUrl.value.trim(),
    }, { headers: { 'Content-Type': 'application/json' } })
    if (msg.success) {
      token.value = ''
      hasToken.value = msg.obj.hasToken
      state.value = msg.obj.state
    }
  } finally { saving.value = false }
}
onMounted(refresh)
onBeforeUnmount(() => { mounted = false; clearTimeout(timer) })
</script>
