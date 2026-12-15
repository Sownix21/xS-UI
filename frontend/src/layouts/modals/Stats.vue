<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="800"
  >
    <v-card
      class="rounded-lg"
      :loading="loading"
    >
      <v-card-title>
        <v-row>
          <v-col cols="auto">
            {{ $t('stats.graphTitle') }}
          </v-col>
          <v-spacer />
          <v-col
            cols="auto"
            class="d-flex align-center ga-3"
          >
            <v-switch
              v-if="mode === 'usage'"
              v-model="autoRefresh"
              color="primary"
              density="compact"
              hide-details
              style="flex: none"
              :label="$t('stats.autoRefresh')"
            />
            <v-icon
              v-if="mode === 'usage'"
              :aria-label="$t('actions.update')"
              icon="mdi-refresh"
              :class="{ 'mdi-spin': loading }"
              @click="loadData"
            >
              <v-tooltip
                activator="parent"
                location="top"
              >
                {{ $t('actions.update') }}
              </v-tooltip>
            </v-icon>
            <v-icon
              :aria-label="$t('actions.close')"
              icon="mdi-close"
              @click="$emit('close')"
            />
          </v-col>
        </v-row>
      </v-card-title>
      <v-card-subtitle>
        {{ $t('objects.' + (resource === 'user' ? 'client' : resource)) + ' · ' + tag }}
      </v-card-subtitle>
      <v-card-text
        class="text-center stats-body"
      >
        <v-btn-toggle
          v-model="mode"
          class="stats-mode"
          color="primary"
          mandatory
          rounded="pill"
          density="comfortable"
        >
          <v-btn
            value="usage"
            prepend-icon="mdi-chart-bar"
          >
            {{ $t('stats.trafficUsage') }}
          </v-btn>
          <v-btn
            value="speed"
            prepend-icon="mdi-pulse"
          >
            {{ $t('stats.liveSpeed') }}
          </v-btn>
        </v-btn-toggle>
        <LiveSpeed
          v-if="visible && mode === 'speed'"
          :key="resource + ':' + tag"
          :resource="resource"
          :tag="tag"
        />
        <div v-if="mode === 'usage'">
          <v-btn-toggle
            v-model="limit"
            class="stats-periods"
            density="compact"
            color="primary"
            :loading="loading"
            mandatory
            group
            inline
            hide-details
            @update:model-value="selectPreset"
          >
            <v-btn
              v-for="p in periods"
              :key="p.value"
              :value="p.value"
            >
              {{ p.title }}
            </v-btn>
            <v-btn :value="0">
              <v-icon icon="mdi-calendar-range" />
            </v-btn>
          </v-btn-toggle>
          <v-row
            v-if="limit === 0"
            dense
            align="center"
            justify="center"
            class="mt-2 mb-1 px-2"
          >
            <v-col
              cols="12"
              sm="5"
            >
              <DatePick
                :expiry="rangeStart"
                :label="$t('stats.from')"
                input-id="statsFrom"
                @submit="setRangeStart"
              />
            </v-col>
            <v-col
              cols="12"
              sm="5"
            >
              <DatePick
                :expiry="rangeEnd"
                :label="$t('stats.to')"
                input-id="statsTo"
                @submit="setRangeEnd"
              />
            </v-col>
          </v-row>
          <v-row
            v-if="loaded"
            dense
            justify="center"
            class="mt-1"
          >
            <v-col cols="auto">
              <v-chip
                size="small"
                color="warning"
                label
              >
                {{ $t('stats.upload') }}: {{ fmt(totalUp) }}
              </v-chip>
            </v-col>
            <v-col cols="auto">
              <v-chip
                size="small"
                color="success"
                label
              >
                {{ $t('stats.download') }}: {{ fmt(totalDown) }}
              </v-chip>
            </v-col>
            <v-col cols="auto">
              <v-chip
                size="small"
                color="primary"
                label
              >
                {{ $t('main.stats.totalUsage') }}: {{ fmt(totalUp + totalDown) }}
              </v-chip>
            </v-col>
          </v-row>
          <v-container
            class="resource-chart"
          >
            <v-skeleton-loader
              v-if="loading && !loaded"
              class="mx-auto border"
              type="image"
            />
            <template v-else>
              <v-alert
                v-if="alert"
                :text="$t('noData')"
                type="warning"
                variant="outlined"
              />
              <BarChart
                v-if="loaded"
                :key="theme.global.name"
                :data="usage"
                :options="<any>options"
              />
            </template>
          </v-container>
        </div>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import { accentColor } from '@/plugins/accent'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import { HumanReadable } from '@/plugins/utils'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
  Filler,
} from 'chart.js'
import type { ChartData } from 'chart.js'
import { ref } from 'vue'
import { useTheme } from 'vuetify'
import { Bar } from 'vue-chartjs'
import LiveSpeed from '@/components/LiveSpeed.vue'
import Data from '@/store/modules/data'
import DatePick from '@/components/DateTime.vue'
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  BarElement,
  Title,
  Tooltip,
  Legend,
  Filler
)
ChartJS.defaults.font.family = 'Vazirmatn'

// api/stats answers with the window it covers and a sparse map of bucket index
// to [upload, download]; buckets with no traffic are simply absent.
interface StatsResponse {
  stats: Record<string, [number, number]>
  startTime: number
  bucketSpan: number
  numBuckets?: number
}

// The query api/stats takes: the resource to chart, plus either a preset span
// or an explicit range.
interface StatsParams {
  resource: string
  tag: string
  limit?: number
  start?: number
  end?: number
}

export default {
  components: {
    BarChart: Bar,
    LiveSpeed,
    DatePick
  },
  props: {
    visible: { type: Boolean, required: true },
    resource: { type: String, required: true },
    tag: { type: String, required: true },
  },
  emits: ['close'],
  data() {
    return {
      theme: useTheme(),
      loading: false,
      mode: 'usage',
      requestID: 0,
      loaded: false,
      alert: false,
      intervalId: <ReturnType<typeof setInterval> | 0>0,
      autoRefresh: localStorage.getItem('statsAutoRefresh') === 'true',
      // Sum of the loaded window, shown as chips above the chart (#1219)
      totalUp: 0,
      totalDown: 0,
      limit: 1,
      rangeStart: 0,
      rangeEnd: 0,
      periods: [
        { value: 1, title: i18n.global.n(1) + i18n.global.t('date.h')},
        { value: 6, title: i18n.global.n(6) + i18n.global.t('date.h')},
        { value: 12, title: i18n.global.n(12) + i18n.global.t('date.h')},
        { value: 24, title: i18n.global.n(1) + i18n.global.t('date.d')},
        { value: 48, title: i18n.global.n(2) + i18n.global.t('date.d')},
        { value: 240, title: i18n.global.n(10) + i18n.global.t('date.d')},
        { value: 480, title: i18n.global.n(20) + i18n.global.t('date.d')},
        { value: 720, title: i18n.global.n(30) + i18n.global.t('date.d')},
      ],
      baseOptions: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: {
          intersect: false,
          mode: 'index',
        },
        elements: {
          point: { pointStyle: 'circle', radius: 0, hitRadius: 10 },
          line: { tension: 0.3, borderWidth: 2 },
        },
        plugins: {
          tooltip: {
            callbacks: {
              footer: (items: { raw: number | null }[]) => {
                return HumanReadable.sizeFormat(items.reduce((acc, c) => acc + (c.raw ?? 0), 0))
              }
            }
          }
        },
        scales: {
          y: {
            grid: {
              color: '#777777',
            },
            beginAtZero: true,
            ticks: {
              callback: function(label: string | number) {
                return label == 0 ? 0 : HumanReadable.sizeFormat(Number(label),0)
              },
              maxTicksLimit: 5
            }
          }
        }
      },
      usage: ref(<ChartData<'bar'>>{}),
    }
  },
  computed: {
    options() {
      const onSurface = this.theme.current.colors['on-surface']
      const dark = this.theme.current.dark
      const text = onSurface
      const gridY = dark ? '#333333' : '#88888850'
      const gridX = 'transparent'
      return {
        ...this.baseOptions,
        animation: { duration: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 240 },
        plugins: {
          ...this.baseOptions.plugins,
          legend: { labels: { color: text } },
        },
        scales: {
          y: {
            ...this.baseOptions.scales.y,
            grid: { color: gridY },
            ticks: { ...this.baseOptions.scales.y.ticks, color: text },
          },
          x: {
            grid: { color: gridX },
            ticks: { color: text },
          },
        },
      }
    },
  },
  watch: {
    mode() {
      this.requestID++
      this.loading = false
      this.stopAutoRefresh()
      if (this.visible && this.mode === 'usage') {
        this.loadData()
        if (this.autoRefresh && this.limit !== 0) this.startAutoRefresh()
      }
    },
    visible(v) {
      if (v) {
        this.limit = 1
        this.rangeStart = 0
        this.rangeEnd = 0
        const mode = Data().enableTraffic ? 'usage' : 'speed'
        if (mode !== this.mode) this.mode = mode
        else if (mode === 'usage') {
          this.loadData()
          if (this.autoRefresh) this.startAutoRefresh()
        }
      } else {
        this.requestID++
        this.loading = false
        this.loaded = false
        this.alert = false
        this.usage.labels = []
        if (this.usage.datasets) {
          this.usage.datasets[0].data = []
          this.usage.datasets[1].data = []
        }
        this.stopAutoRefresh()
      }
    },
    autoRefresh(v) {
      localStorage.setItem('statsAutoRefresh', v ? 'true' : 'false')
      // Live refresh only makes sense on presets, not a fixed custom range
      if (v && this.limit !== 0) this.startAutoRefresh()
      else this.stopAutoRefresh()
    }
  },
  beforeUnmount() {
    this.requestID++
    this.stopAutoRefresh()
  },
  methods: {
    async loadData() {
      const requestID = ++this.requestID
      this.loading = true
      const params: StatsParams = { resource: this.resource, tag: this.tag }
      let span = this.limit
      if (this.limit === 0) {
        if (!this.rangeStart || !this.rangeEnd || this.rangeEnd <= this.rangeStart) {
          this.alert = true
          this.loaded = false
          this.loading = false
          return
        }
        params.start = this.rangeStart
        params.end = this.rangeEnd
        span = Math.max(1, Math.round((this.rangeEnd - this.rangeStart) / 3600))
      } else {
        params.limit = this.limit
      }
      const data = await HttpUtils.get<StatsResponse>('api/stats', params, { timeout: 10000 })
      if (requestID !== this.requestID) return
      if (data.success && data.obj?.stats) {
        const {stats, bucketSpan, startTime} = data.obj
        const count = data.obj.numBuckets ?? 360
        const l = i18n.global.locale.value
        const labels = <string[]>[]
        const uplinkData = <(number|null)[]>[]
        const downlinkData = <(number|null)[]>[]
        this.totalUp = 0
        this.totalDown = 0
        for (let i = 0; i<count; i++) {
          const step = startTime + (i*bucketSpan)
          labels.push(this.genLable(step*1000,l,span))
          if (!stats[i]) {
            uplinkData.push(null)
            downlinkData.push(null)
          } else {
            uplinkData.push(stats[i][0])
            downlinkData.push(stats[i][1])
            this.totalUp += stats[i][0] ?? 0
            this.totalDown += stats[i][1] ?? 0
          }
        }
        this.usage = {
          labels: labels,
          datasets: [
            {
              label: i18n.global.t('stats.upload'),
              backgroundColor: accentColor(this.theme.current.dark,this.theme.current.dark ? '#85dfbe' : '#087766'),
              borderRadius: 4, maxBarThickness: 18,
              data: uplinkData
            },
            {
              label: i18n.global.t('stats.download'),
              backgroundColor: this.theme.current.dark ? '#efb580' : '#a65e2b',
              borderRadius: 4, maxBarThickness: 18,
              data: downlinkData
            }
          ],
        }
        this.loaded = true
        this.alert = false
      } else {
        this.alert = true
        this.loaded = false
      }
      this.loading = false
    },
    startAutoRefresh() {
      if (!this.intervalId) {
        this.intervalId = setInterval(() => { if (!this.loading) this.loadData() }, 10000)
      }
    },
    stopAutoRefresh() {
      if (this.intervalId) {
        clearInterval(this.intervalId)
        this.intervalId = 0
      }
    },
    selectPreset(v:number) {
      if (v === 0) {
        // Custom range mode: default to the last 24h, never live-refresh
        if (!this.rangeStart || !this.rangeEnd) {
          const now = Math.floor(Date.now() / 1000)
          this.rangeEnd = now
          this.rangeStart = now - 86400
        }
        this.stopAutoRefresh()
      } else if (this.autoRefresh) {
        // Back to a preset: resume live mode only when the user opted in
        this.startAutoRefresh()
      }
      this.loadData()
    },
    setRangeStart(v:number) {
      this.rangeStart = v
      this.loadData()
    },
    setRangeEnd(v:number) {
      this.rangeEnd = v
      this.loadData()
    },
    fmt(v: number) {
      return HumanReadable.sizeFormat(v)
    },
    genLable(step:number, locale: string, limit: number) {
      return new Date(step).toLocaleString(locale,{
        month: limit < 480 ? undefined : '2-digit',
        day: limit < 24 ? undefined : '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
      })
    },
  }
}
</script>