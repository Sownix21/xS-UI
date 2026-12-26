<template>
  <div class="networks">
    <p
      v-if="failed"
      role="alert"
    >
      {{ t('loadError') }}
    </p>
    <v-progress-linear
      v-if="!report&&!failed"
      indeterminate
      :aria-label="t('networks')"
    />
    <template v-if="report">
      <section
        v-if="report.Geo.ASNDate"
        class="health"
      >
        <div class="tools">
          <h3>{{ t('health') }}</h3>
          <small v-if="report.Complete">{{ time(report.Window) }}</small>
        </div>
        <p v-if="!report.Complete">
          {{ t('needSample') }}
        </p>
        <p v-else-if="!health.length">
          {{ t('noISP') }}
        </p>
        <template v-else>
          <small>{{ t('healthHint') }}</small>
          <div class="checks">
            <article
              v-for="r in health.slice(0,expanded?health.length:3)"
              :key="JSON.stringify([r.ASN,r.Inbound,r.Protocol])"
              class="check"
            >
              <div class="tools">
                <strong><bdi>{{ provider(r) }}</bdi></strong>
                <v-chip
                  :color="r.status.color"
                  size="small"
                >
                  {{ t(r.status.key) }}
                </v-chip>
              </div>
              <div><bdi>{{ inbound(r) }}</bdi> · <bdi>{{ r.Protocol }}</bdi></div>
              <small v-if="r.status.key==='possible'">{{ t('silence',{n:r.Baseline}) }}</small>
              <template v-else>
                <small>{{ t('Closed') }} {{ r.Closed }} · {{ t('download') }} <bdi>{{ percent(r.Replied,r.Closed) }}</bdi></small>
                <small v-if="r.Closed">{{ t('earlyCount',{n:r.Early,total:r.Closed}) }} <bdi>({{ percent(r.Early,r.Closed) }})</bdi></small>
                <small v-if="r.OtherClosed>=20">{{ t('peers',{rate:'\u2066'+percent(r.OtherEarly,r.OtherClosed)+'\u2069'}) }}</small>
              </template>
              <v-btn
                size="small"
                variant="tonal"
                @click="inspect(r)"
              >
                {{ t('details') }}
              </v-btn>
            </article>
          </div>
          <v-btn
            v-if="health.length>3"
            variant="text"
            :aria-expanded="expanded"
            @click="expanded=!expanded"
          >
            {{ expanded?t('less'):t('more',{n:health.length}) }}
          </v-btn>
        </template>
      </section>
      <v-card class="setup pa-4">
        <div class="tools">
          <h3>{{ t('databases') }}</h3>
          <v-chip
            v-for="(stamp,name) in {ASN:report.Geo.ASNDate,City:report.Geo.CityDate}"
            :key="name"
            size="small"
            :color="stamp?'success':'warning'"
          >
            {{ label(name) }} · {{ stamp?date(stamp):t('missing') }}
          </v-chip>
          <v-spacer />
          <v-btn
            variant="tonal"
            prepend-icon="mdi-download"
            :loading="report.Geo.Updating"
            :disabled="busy"
            @click="save(true)"
          >
            {{ ready?t('update'):t('install') }} DB-IP Lite
          </v-btn>
        </div>
        <p v-if="!ready">
          {{ t('setup') }}
        </p>
        <small>{{ t('privacy') }}</small>
        <p
          v-if="report.Geo.Error"
          role="alert"
        >
          {{ t('dbError') }} <small dir="ltr">{{ report.Geo.Error }}</small>
        </p>
        <div class="tools">
          <v-text-field
            v-model.number="days"
            type="number"
            min="1"
            max="90"
            :label="t('retention')"
            hide-details
            class="days"
          />
          <v-switch
            v-model="monthly"
            :label="t('monthly')"
            hide-details
          />
          <v-btn
            variant="tonal"
            :disabled="busy || !valid || !dirty"
            @click="save(false)"
          >
            {{ t('save') }}
          </v-btn>
        </div>
        <small
          v-if="days<report.Days"
          class="text-warning"
        >{{ t('prune',{n:days}) }}</small>
      </v-card>
      <div
        ref="filterBar"
        class="filters"
      >
        <v-select
          v-model="hours"
          :label="t('period')"
          :items="periods"
          hide-details
        />
        <v-autocomplete
          v-for="f in filters"
          :key="f.label"
          v-model="f.value"
          variant="outlined"
          :items="f.items"
          :label="t(f.label)"
          clearable
          hide-details
        />
      </div>
      <HealthTrend
        v-if="trend"
        :asn="trend.ASN"
        :title="provider(trend)"
        :hours="hours"
        :end="report.Window+300"
        :inbound="filters[1].value||''"
        :protocol="filters[2].value?.split(' / ')[0]||''"
      />
      <div class="analysis">
        <HeatMap
          :rows="filtered"
          :selected="selected"
          @select="selected=$event"
        />
        <div class="incidents">
          <h3>{{ t('incidents') }}</h3>
          <small>{{ t('incidentHint') }}</small>
          <p v-if="!issues.length">
            {{ t('none') }}
          </p>
          <div class="events">
            <article
              v-for="(i,index) in issues"
              :key="index"
            >
              <strong class="text-warning">{{ t(issueKey(i.Kind)) }}</strong> · {{ time(i.Time) }}
              <div><bdi>{{ provider(i) }}</bdi> · <bdi>{{ i.Inbound }}</bdi> · {{ i.Protocol }}</div>
              <div :class="i.Recovered?'text-success':''">
                {{ i.Recovered?t('recovered')+' · '+time(i.Recovered):t('unresolved') }} · {{ t('minute',{n:Math.max(5,Math.round(((i.Recovered||report.Window+300)-i.Time)/60))}) }}
              </div>
              <v-btn
                size="small"
                variant="text"
                @click="inspect(i)"
              >
                {{ t('History') }}
              </v-btn>
              <small v-if="i.Closed">{{ t('earlyCount',{n:i.Early,total:i.Closed}) }}</small>
              <small v-else>{{ t('silence',{n:i.Baseline}) }}</small>
            </article>
          </div>
        </div>
      </div>
      <div class="tools">
        <h3>{{ t('compare') }}</h3>
        <v-switch
          v-model="diagnostics"
          :label="t('pathDiagnostics')"
          color="primary"
          hide-details
          class="flex-grow-0"
        />
        <HelpTip :text="t('diagnosticsHelp')" />
        <v-spacer />
        <v-select
          v-model="dimension"
          :label="t('group')"
          :items="Object.keys(groups).map(value=>({value,title:t(value)}))"
          hide-details
          class="dimension"
        />
      </div>
      <small>{{ t('since',{time:time(report.Since)}) }}</small>
      <v-table
        v-if="diagnostics"
        density="comfortable"
        class="diagnostics"
      >
        <thead>
          <tr>
            <th>{{ t(dimension) }}</th><th>{{ t('quality') }}</th><th>{{ t('signals') }}</th>
            <th>{{ t('authFailures') }}</th><th>{{ t('tlsFailed') }}</th><th>{{ t('handshake') }}</th>
            <th>TCP RTT</th><th>{{ t('retrans') }}</th><th>{{ t('Early') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in pageRows"
            :key="r.label"
          >
            <td><bdi>{{ r.label }}</bdi></td>
            <td><bdi>{{ quality(r)===null?'—':quality(r)+'/100' }}</bdi></td>
            <td>
              <div v-if="!signals(r).length">
                {{ r.Closed>=20?t('normal'):t('limited') }}
              </div>
              <div
                v-for="signal in signals(r)"
                :key="signal"
                class="text-warning"
              >
                {{ t(signal) }}
              </div>
            </td>
            <td>{{ r.AuthFailures || '—' }}</td>
            <td><bdi>{{ r.TLSFailures+r.TLSCount ? r.TLSFailures+'/'+(r.TLSFailures+r.TLSCount) : '—' }}</bdi></td>
            <td><bdi>{{ meanMS(r.TLSMicros,r.TLSCount) }}</bdi></td>
            <td>
              <bdi>{{ meanMS(r.RTTMicros,r.TCPSamples) }}</bdi>
              <small v-if="r.TCPSamples"> ({{ r.TCPSamples }})</small>
            </td>
            <td><bdi>{{ r.Segments ? r.Retransmits+'/'+r.Segments : '—' }}</bdi></td>
            <td><bdi>{{ percent(r.Early,r.Closed) }}</bdi></td>
          </tr>
        </tbody>
      </v-table>
      <v-table
        v-else
        density="comfortable"
      >
        <thead><tr><th>{{ t(dimension) }}</th><th>{{ t('Opened') }}</th><th>{{ t('Closed') }}</th><th>{{ t('download') }}</th><th>{{ t('Early') }}</th><th>{{ t('average') }}</th><th>↑ MiB</th><th>↓ MiB</th></tr></thead>
        <tbody>
          <tr
            v-for="r in pageRows"
            :key="r.label"
          >
            <td>{{ r.label }}</td><td>{{ r.Opened }}</td><td>{{ r.Closed }}</td>
            <td><bdi>{{ percent(r.Replied,r.Closed) }}</bdi></td>
            <td :class="{'text-warning':r.Closed>=20&&r.Early*2>=r.Closed}">
              <bdi>{{ percent(r.Early,r.Closed) }}</bdi>
            </td>
            <td>{{ r.Closed?t('second',{n:(r.DurationMS/r.Closed/1000).toFixed(1)}):'—' }}</td>
            <td>{{ (r.Up/1048576).toFixed(2) }}</td><td>{{ (r.Down/1048576).toFixed(2) }}</td>
          </tr>
        </tbody>
      </v-table>
      <p v-if="!table.length">
        {{ t('empty') }}
      </p>
      <v-pagination
        v-if="pages>1"
        v-model="page"
        :length="pages"
        :total-visible="5"
      />
    </template>
  </div>
</template>
<script setup lang="ts">
import {computed,onMounted,onUnmounted,ref,shallowRef,watch} from 'vue'
import {usePulseLocale} from '@/locales/pulse'
import Http from '@/plugins/httputil'
import {operation} from '@/plugins/operations'
import HealthTrend from './HealthTrend.vue'
import HeatMap from './HeatMap.vue'
import {quality,signals,meanMS,percent,point,provider as rawProvider,summarize,assessment,issueKey,type PathRow,type Health} from './metrics'

interface Incident extends Pick<PathRow,'ASN'|'ISP'|'Inbound'|'Protocol'|'Closed'|'Early'> {
  Time:number
  Recovered:number
  Kind:string
  Baseline:number
}
interface Report {
  Health:Health[]|null
  Complete:boolean
  Window:number
  Geo:{ASNDate:number,CityDate:number,Updating:boolean,Error:string}
  Days:number
  Monthly:boolean
  Since:number
  Paths:PathRow[]|null
  Issues:Incident[]|null
}
const {t,label,date,time}=usePulseLocale()
const report=shallowRef<Report>()
const hours=ref(24), days=ref(14), monthly=ref(false)
const failed=ref(false), busy=ref(false)
const ready=computed(()=>report.value?.Geo.ASNDate && report.value.Geo.CityDate)
const valid=computed(()=>Number.isInteger(days.value)&&days.value>=1&&days.value<=90)
const dirty=computed(()=>days.value!==report.value?.Days||monthly.value!==report.value?.Monthly)
const periods=computed(()=>{
  const max=(report.value?.Days||14)*24
  return [...new Set([1,6,24,168,720,max])].filter(h=>h<=max).map(h=>({title:h<24?t('hour',{n:h}):t('day',{n:h/24}),value:h}))
})
const rows=computed(()=>report.value?.Paths||[])
const provider=(r:Pick<PathRow,'ISP'|'ASN'>)=>r.ASN?rawProvider(r):t(r.ISP==='Local / private'?'private':'unknown')
const inbound=(r:Pick<PathRow,'Inbound'>)=>r.Inbound||t('unknown')
const protocol=(r:PathRow)=>(r.Protocol||t('unknown'))+' / '+r.Transport.toUpperCase()
const region=(r:PathRow)=>[country(r),r.Region].filter(Boolean).join(' · ')
const country=(r:PathRow)=>r.Country||t('unknown')
const dimensions = { 'isp':provider, Inbound:inbound, Protocol:protocol, Country:country, Region:region }
const filters=ref(Object.entries(dimensions).map(([label,key])=>({
  label,key,value:null as string|null,items:[] as string[]
})))
watch(rows,rs=>{
  for(const f of filters.value)f.items=[...new Set(rs.map(f.key))].sort()
})
const filtered=computed(()=>rows.value.filter(r=>filters.value.every(f=>!f.value||f.key(r)===f.value)))
const issues=computed(()=>(report.value?.Issues||[]).filter(i=>
  (!filters.value[0].value||filters.value[0].value===provider(i))&&
  (!filters.value[1].value||filters.value[1].value===inbound(i))))
const groups={
  ...dimensions,
  byInbound:(r:PathRow)=>provider(r)+' · '+inbound(r),
  byProtocol:(r:PathRow)=>provider(r)+' · '+protocol(r),
  owner:(r:PathRow)=>r.Organization||provider(r),
}
const diagnostics=ref(false)
const dimension=ref<keyof typeof groups>('isp')
const selected=ref('')
const expanded=ref(false)
const filterBar=ref<HTMLElement>()
const health=computed(()=>(report.value?.Health??[]).map(r=>({...r,status:assessment(r)}))
  .sort((a,b)=>a.status.priority-b.status.priority || b.Early/Math.max(1,b.Closed)-a.Early/Math.max(1,a.Closed) || b.Closed-a.Closed))
const picked=ref<Incident|Health>()
const trend=computed(()=>{
 const isp=filters.value[0].value
 if (!isp)return
 if(picked.value&&provider(picked.value)===isp)return picked.value
 return rows.value.find(r=>r.ASN&&provider(r)===isp)
})
function inspect(r:Health|Incident){
  picked.value=r
  selected.value=''
  filters.value.forEach(f=>{f.value=f.label==='isp'?provider(r):f.label==='Inbound'?inbound(r):null})
  dimension.value='byProtocol'
  filterBar.value?.scrollIntoView({block:'start'})
}
const table=computed(()=>summarize(filtered.value.filter(r=>!selected.value||point(r)===selected.value&&r.Located),groups[dimension.value]))
const page=ref(1)
const pages=computed(()=>Math.ceil(table.value.length/20))
const pageRows=computed(()=>table.value.slice((page.value-1)*20,page.value*20))
watch([dimension,selected,hours,()=>filters.value.map(f=>f.value).join('|')],()=>page.value=1)
watch(pages,n=>page.value=Math.max(1,Math.min(n,page.value)))
let seq=0,timer:number
async function load(reset=false){
  if(document.hidden)return
  clearTimeout(timer)
  const id=++seq
  const r=await Http.get<Report>('api/pulseNetworks',{hours:hours.value})
  if(seq!==id)return
  failed.value=!r.success
  if(!r.success)return
  if(!report.value||reset||!dirty.value){
    days.value=r.obj.Days
    monthly.value=r.obj.Monthly
  }
  report.value=r.obj
  if(hours.value>r.obj.Days*24) hours.value=r.obj.Days*24
  if(r.obj.Geo.Updating)timer=window.setTimeout(()=>load(),5000)
}
async function save(download:boolean){
  busy.value=true
  try{
    const ok=download?await operation<boolean>('pulseDownload'):await operation<boolean>('pulseSettings',{Days:days.value,Monthly:monthly.value})
    if(ok)await load(!download)
  }finally{busy.value=false}
}
watch(hours,()=>load())
onMounted(()=>load())
onUnmounted(()=>{seq++;clearTimeout(timer)})
defineExpose({load})
</script>
<style scoped>
.filters{scroll-margin-block-start:96px}
.checks{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(270px,100%),1fr));gap:12px}
.check{display:flex;flex-direction:column;align-items:flex-start;gap:7px;background:rgba(var(--v-theme-on-surface),.045);border-radius:20px;padding:16px}
.check .v-btn{margin-block-start:auto}
.check .tools{max-width:100%}
.check .tools strong{overflow-wrap:anywhere;min-width:0}
.check .v-chip{max-width:100%}
.networks,.setup,.incidents,.health{display:grid;grid-template-columns:minmax(0,1fr);gap:16px;align-content:start}
.tools{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.filters{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(175px,100%),1fr));gap:16px}
.days,.dimension{flex:1 1 200px;max-width:260px}
.analysis{display:grid;grid-template-columns:minmax(0,1.7fr) minmax(260px,1fr);gap:22px}
.events{overflow:auto;max-height:340px}
article{padding-block:12px;border-top:1px solid rgba(var(--v-theme-on-surface),.15);overflow-wrap:anywhere}
small,p{opacity:.83;line-height:1.55}
th,td{white-space:nowrap;font-variant-numeric:tabular-nums}
@media(max-width:850px){.analysis{grid-template-columns:minmax(0,1fr)}}
 .diagnostics :deep(th), .diagnostics bdi {white-space:nowrap}
.diagnostics td:nth-child(3){min-width:13rem;white-space:normal;padding-block:8px}
</style>
