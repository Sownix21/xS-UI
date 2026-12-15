<template>
  <div class="live-speed">
    <v-btn-toggle
      v-model="windowSeconds"
      class="stats-periods"
      :aria-label="t('stats.liveSpeed')"
      color="primary"
      density="compact"
      mandatory
    >
      <v-btn
        v-for="seconds in [30, 60, 120]"
        :key="seconds"
        :value="seconds"
      >
        {{ durationLabel(seconds) }}
      </v-btn>
    </v-btn-toggle>
    <div
      class="stats-readouts"
      aria-live="off"
    >
      <span
        v-for="(label, index) in [$t('stats.upload'), $t('stats.download')]"
        :key="label"
      >
        <small>{{ label }}</small>
        <strong>{{ latest ? rate(index === 0 ? latest.up : latest.down) : '—' }}</strong>
      </span>
    </div>
    <div class="resource-chart">
      <Line
        v-if="latest"
        :data="chart"
        :options="options"
        :aria-label="$t('stats.liveSpeed')"
      />
      <p
        v-else
        class="stats-placeholder"
        role="status"
      >
        {{ $t(status) }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { accentColor } from '@/plugins/accent'
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { Line } from 'vue-chartjs'
import { Chart, CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler } from 'chart.js'
import type { ChartOptions } from 'chart.js'
import { useTheme } from 'vuetify'
import { useI18n } from 'vue-i18n'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import { areaSeries } from '@/plugins/chartStyle'

Chart.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler)
const props = defineProps<{ resource: string, tag: string }>()
const { t, locale } = useI18n()
const theme = useTheme()
interface Sample { epoch: string, elapsedMs: number, up: number, down: number }
interface Point { time: number, up: number, down: number }
const points = ref<Point[]>([])
const latest = computed(() => points.value.at(-1))
const windowSeconds = ref(120)
const visiblePoints = computed(() => {
  const cutoff = (latest.value?.time ?? 0) - windowSeconds.value * 1000
  return points.value.filter(point => point.time >= cutoff)
})
const durationLabel = (seconds: number) => new Intl.NumberFormat(locale.value, {
  style: 'unit', unit: seconds < 60 ? 'second' : 'minute', unitDisplay: 'short',
}).format(seconds < 60 ? seconds : seconds / 60)
const status = ref('stats.measuring')
const rate = (bytes: number) => (bytes === 0 ? '0 ' + t('stats.B') : HumanReadable.sizeFormat(bytes)) + '/s'
const chart = computed(() => ({
  labels: visiblePoints.value.map(p => new Date(p.time).toLocaleTimeString(locale.value)),
  datasets: [
    { label: t('stats.upload'), ...areaSeries(accentColor(theme.current.value.dark,theme.current.value.dark ? '#85dfbe' : '#087766')), data: visiblePoints.value.map(p => p.up) },
    { label: t('stats.download'), ...areaSeries(theme.current.value.dark ? '#efb580' : '#a65e2b'), data: visiblePoints.value.map(p => p.down) },
  ],
}))
const options = computed<ChartOptions<'line'>>(() => ({
  responsive: true, maintainAspectRatio: false,
  animation: { duration: matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 220 },
  interaction: { mode: 'index', intersect: false },
  color: String(theme.current.value.colors['on-surface']),
  scales: {
    x: { grid: { display: false }, ticks: { maxTicksLimit: 5, color: String(theme.current.value.colors['on-surface']) } },
    y: { beginAtZero: true, ticks: { callback: value => rate(Number(value)), maxTicksLimit: 5, color: String(theme.current.value.colors['on-surface']) } },
  },
  plugins: { tooltip: { callbacks: { label: item => item.dataset.label + ' · ' + rate(Number(item.raw)) } } },
}))

let previous: Sample | null = null
let timer: ReturnType<typeof setTimeout>
let active = true
async function poll() {
  try {
    const result = await HttpUtils.get<Sample | null>('api/stats', { ...props, mode: 'speed' }, { timeout: 8000 })
    if (!active) return
    const sample = result.success ? result.obj : null
    if (sample && previous && sample.epoch === previous.epoch && sample.elapsedMs > previous.elapsedMs &&
        sample.up >= previous.up && sample.down >= previous.down) {
      const seconds = (sample.elapsedMs - previous.elapsedMs) / 1000
      points.value = [...points.value.slice(-59), { time: Date.now(), up: (sample.up - previous.up) / seconds,
        down: (sample.down - previous.down) / seconds }]
    } else {
      points.value = []
      status.value = sample ? 'stats.measuring' : result.success ? 'stats.offline' : 'failed'
    }
    previous = sample
  } finally {
    if (active) timer = setTimeout(poll, 2000)
  }
}
onMounted(poll)
onBeforeUnmount(() => { active = false; clearTimeout(timer) })
</script>
