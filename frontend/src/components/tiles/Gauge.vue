<script lang="ts" setup>
import { HumanReadable } from '@/plugins/utils'
import { computed } from 'vue'

// One resource reading. Memory, disk and swap report a pair; cpu is a percent.
interface Usage {
  current: number
  total: number
}

interface TilesData {
  cpu?: number
  mem?: Usage
  dsk?: Usage
  swp?: Usage
}

// A gauge shows either a single label (cpu, or the empty dash) or a
// current-over-total pair, each number carrying its own unit suffix.
interface GaugeReading {
  percent: number
  text?: string
  pair?: {
    current: string
    currentUnit: string
    total: string
    totalUnit: string
  }
}

const props = defineProps<{
  tilesData: TilesData
  type: string
}>()

const gaugeData = (d?: Usage): GaugeReading => {
  if (!d?.total) return { percent: 0, text: '-' }
  const curr = d.current === 0 ? ['0'] : HumanReadable.sizeFormat(d.current, 1).split(' ')
  const total = HumanReadable.sizeFormat(d.total, 1).split(' ')
  if (curr[1] == total[1]) curr[1] = ''
  return {
    percent: Math.ceil(d.current * 100 / d.total),
    pair: {
      current: curr[0],
      currentUnit: curr[1] ?? '',
      total: total[0],
      totalUnit: total[1] ?? '',
    }
  }
}

const data = computed((): GaugeReading => {
  const d = props.tilesData
  switch (props.type) {
    case 'g-cpu':
      if (d.cpu == null) return { percent: 0, text: '—' }
      return { percent: d.cpu ?? 0, text: Math.ceil(d.cpu ?? 0) + "%" }
    case 'g-mem':
      return gaugeData(d.mem)
    case 'g-dsk':
      return gaugeData(d.dsk)
    case 'g-swp':
      return gaugeData(d.swp)
  }
  return { percent: 0, text: '-'}
})

const gaugeColor = computed(() => {
  if (data.value.percent > 90) return 'error'
  if (data.value.percent > 70) return 'warning'
  return 'primary'
})
</script>

<template>
  <div class="meter">
    <strong dir="ltr">{{ data.text ?? data.pair?.current }}<small v-if="data.pair">{{ data.pair.currentUnit || data.pair.totalUnit }}</small></strong>
    <v-progress-linear
      :model-value="data.percent"
      :color="gaugeColor"
      height="7"
      rounded
    />
    <span
      v-if="data.pair"
      dir="ltr"
    >{{ data.percent }}% · {{ data.pair.total }} {{ data.pair.totalUnit }}</span>
  </div>
</template>
