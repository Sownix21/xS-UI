<template>
  <div class="chart-frame">
    <Line
      v-if="samples.length"
      :data="data"
      :options="options"
    />
    <span
      v-else
      class="chart-pending"
    >{{ $t('loading') }}</span>
  </div>
</template>

<script lang="ts" setup>
import { accentColor } from '@/plugins/accent'
import { computed, ref, watch } from 'vue'
import { useTheme } from 'vuetify'
import { useI18n } from 'vue-i18n'
import { Line } from 'vue-chartjs'
import { Chart, CategoryScale, LinearScale, PointElement, LineElement, Filler, Legend, Tooltip } from 'chart.js'
import type { ChartOptions } from 'chart.js'
import { HumanReadable } from '@/plugins/utils'
import { areaSeries } from '@/plugins/chartStyle'

Chart.register(CategoryScale, LinearScale, PointElement, LineElement, Filler, Legend, Tooltip)

interface Usage {
  current: number
  total: number
}

interface NetUsage {
  recv: number
  sent: number
  precv: number
  psent: number
}

interface DiskIo {
  read: number
  write: number
}

// The reading a chart draws. Only the section its own type needs is read, and
// every reading carries that section whole.
interface TilesData {
  cpu: number
  mem: Usage
  net: NetUsage
  dio: DiskIo
}

const props = defineProps<{ tilesData: TilesData, type: string }>()
const theme = useTheme()
const { t, locale } = useI18n()
const samples = ref<{ at: number, values: number[] }[]>([])
let previous: { at: number, totals: number[] } | undefined
const percent = computed(() => ['h-cpu', 'h-mem'].includes(props.type))

watch(() => props.tilesData, (reading) => {
  const at = Date.now()
  let values: number[]
  if (percent.value) {
    const value = props.type === 'h-cpu' ? reading.cpu : reading.mem?.current * 100 / reading.mem?.total
    if (!Number.isFinite(value)) return
    values = [value]
  } else {
    let totals: number[]
    if (props.type === 'h-dio' && reading.dio) totals = [reading.dio.write, reading.dio.read]
    else if (props.type === 'hp-net' && reading.net) totals = [reading.net.psent, reading.net.precv]
    else if (props.type === 'h-net' && reading.net) totals = [reading.net.sent, reading.net.recv]
    else return
    const last = previous
    previous = { at, totals }
    if (!last || at <= last.at) return
    values = totals.map((n, i) => Math.max(0, n - last.totals[i]) * 1000 / (at - last.at))
  }
  samples.value = [...samples.value.slice(-39), { at, values }]
}, { immediate: true })

const data = computed(() => {
  const labels = percent.value ? ['%'] : props.type === 'h-dio' ? [t('main.chart.write'), t('main.chart.read')] : [t('stats.upload'), t('stats.download')]
  const colors = theme.current.value.dark ? [accentColor(true,'#85dfbe'), '#efb580'] : [accentColor(false,'#087766'), '#a65e2b']
  return {
    labels: samples.value.map(s => new Date(s.at).toLocaleTimeString(locale.value)),
    datasets: labels.map((label, i) => ({ ...areaSeries(colors[i]), label, data: samples.value.map(s => s.values[i]) })),
  }
})

function format(value: number) {
  if (value === 0) return '0'
  if (percent.value) return Math.round(value) + '%'
  return (props.type === 'hp-net' ? HumanReadable.packetFormat(value, 1) : HumanReadable.sizeFormat(value, 1)) + '/s'
}

const options = computed<ChartOptions<'line'>>(() => {
  const text = String(theme.current.value.colors['on-surface'])
  return {
    responsive: true, maintainAspectRatio: false,
    animation: { duration: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 220 },
    interaction: { intersect: false, mode: 'index' },
    plugins: {
      legend: { display: !percent.value, position: 'bottom', labels: { color: text, usePointStyle: true, pointStyle: 'rectRounded', pointStyleWidth: 10, boxHeight: 6, padding: 14 } },
      tooltip: { callbacks: { label: item => item.dataset.label + '  ' + format(Number(item.raw)) } },
    },
    scales: {
      x: { display: false },
      y: { beginAtZero: true, max: percent.value ? 100 : undefined, border: { display: false },
        ticks: { maxTicksLimit: 4, color: text, callback: value => format(Number(value)) },
        grid: { color: theme.current.value.dark ? '#ffffff14' : '#172c2018' } },
    },
  }
})
</script>
