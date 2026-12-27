<template>
  <v-menu
    v-model="open"
    open-on-hover
    open-on-focus
    open-on-click
    location="top"
    :open-delay="180"
    :close-delay="200"
    :close-on-content-click="false"
    :offset="4"
  >
    <template #activator="{ props: trigger }">
      <button
        v-bind="trigger"
        type="button"
        class="client-ip-trigger"
        :aria-label="label"
      >
        <span :class="['limit-indicator', { 'limit-indicator--lit': lit }]" />
      </button>
    </template>
    <v-card
      class="ip-snapshot pa-4"
      tabindex="0"
    >
      <strong><bdi>{{ name }}</bdi></strong>
      <p v-if="!details">
        {{ $t(failed ? 'failed' : 'loading') }}
      </p>
      <template v-else>
        <h4>
          {{ $t('main.stats.activeIPs') }}
          <bdi dir="ltr">{{ details.slots }}{{ limit ? ' / ' + limit : '' }}</bdi>
        </h4>
        <div
          v-for="ip in details.active"
          :key="ip"
        >
          <bdi dir="ltr">{{ ip }}</bdi>
        </div>
        <span v-if="!details.active?.length">—</span>
        <small v-if="details.active?.length > details.slots">{{ $t('stats.ipGrouping') }}</small>
        <h4>{{ $t('stats.refusedAddresses') }}</h4>
        <div
          v-for="item in details.refused"
          :key="item.ip"
          class="ip-refusal"
        >
          <bdi dir="ltr">{{ item.ip }}</bdi>
          <bdi>{{ new Date(item.at * 1000).toLocaleTimeString(locale) }}</bdi>
        </div>
        <small v-if="!details.refused?.length">{{ $t('stats.noRejection') }}</small>
      </template>
    </v-card>
  </v-menu>
</template>

<script lang="ts" setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import HttpUtils from '@/plugins/httputil'

interface Snapshot {
  slots: number
  active: string[]
  refused: { ip: string, at: number }[]
}

const props = defineProps<{ name: string, label: string, lit: boolean, limit?: number }>()
const { locale } = useI18n()
const open = ref(false)
const failed = ref(false)
const details = ref<Snapshot>()

watch([open, () => props.name], ([visible, user], _, cleanup) => {
  details.value = undefined
  failed.value = false
  if (!visible) return
  const controller = new AbortController()
  let timer: number | undefined
  cleanup(() => {
    controller.abort()
    window.clearTimeout(timer)
  })
  async function refresh() {
    const response = await HttpUtils.get<Snapshot>('api/clientIPs', { user }, { signal: controller.signal })
    if (controller.signal.aborted) return
    details.value = response.success ? response.obj : undefined
    failed.value = !details.value
    if (!failed.value) timer = window.setTimeout(refresh, 5000)
  }
  void refresh()
})
</script>

<style scoped>
.client-ip-trigger {
  appearance: none; background: transparent; padding: 0; border: 0;
  display: inline-grid; place-items: center; flex: none; cursor: pointer;
  inline-size: 24px; block-size: 28px; margin-inline: -9px -5px; border-radius: 12px;
}
.client-ip-trigger:focus-visible { outline: 2px solid rgb(var(--v-theme-primary)); }
.ip-snapshot {
  width: min(340px, 88vw); max-height: 60vh; overflow-y: auto;
  overscroll-behavior: contain; overflow-wrap: anywhere; font-size: .88rem;
  font-variant-numeric: tabular-nums; user-select: text;
}
.ip-snapshot h4 { margin-block: 10px 4px; color: rgb(var(--v-theme-primary)); }
.ip-refusal { display: flex; flex-wrap: wrap; gap: 0 10px; justify-content: space-between; }
</style>
