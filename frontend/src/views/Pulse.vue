<template>
  <section class="pulse">
    <header>
      <h2>Pulse</h2>
      <v-chip :color="data?.Running?'success':'warning'">
        {{ data?.Running?t('monitoring'):t('waiting') }}
      </v-chip>
      <v-spacer />
      <v-btn
        icon="mdi-refresh"
        :aria-label="t('refresh')"
        @click="load"
      />
    </header>
    <v-btn-toggle
      v-model="section"
      mandatory
      variant="tonal"
      color="primary"
      class="tabs"
    >
      <v-btn value="live">
        {{ t('live') }}
      </v-btn>
      <v-btn value="networks">
        {{ t('networks') }}
      </v-btn>
    </v-btn-toggle>
    <Networks
      v-if="section==='networks'"
      ref="networks"
    />
    <template v-else>
      <div class="metrics">
        <v-card
          v-for="key in keys"
          :key="key"
          class="pa-4"
        >
          <small>{{ label(key) }}</small>
          <h2>{{ samples.at(-1)?.[key]??'—' }}</h2>
          <svg
            viewBox="0 0 220 50"
            role="img"
            :aria-label="label(key)+' · '+t('History')"
          >
            <polyline
              :points="points(key)"
              fill="none"
              stroke="currentColor"
              stroke-width="2.5"
              stroke-linejoin="round"
            />
          </svg>
        </v-card>
      </div>
      <p>{{ t('sample') }}</p>
      <v-select
        v-model="windowSize"
        :label="t('History')"
        :items="[1,6,24].map(n=>({title:t('hour',{n}),value:n*120}))"
        hide-details
      />
      <h3>{{ t('activity') }}</h3>
      <v-table>
        <thead>
          <tr>
            <th
              v-for="h in ['Inbound','TCP','UDP','Idle','Opened','Early','↑ KiB','↓ KiB']"
              :key="h"
            >
              {{ label(h) }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in data?.Inbounds"
            :key="r.Inbound"
          >
            <td>{{ r.Inbound }}</td><td>{{ r.TCP }}</td><td>{{ r.UDP }}</td><td>{{ r.Idle }}</td><td>{{ r.Opened }}</td><td>{{ r.Early }}</td><td>{{ Math.round(r.Up/1024) }}</td><td>{{ Math.round(r.Down/1024) }}</td>
          </tr>
        </tbody>
      </v-table>
      <small>{{ t('earlyHint') }}</small>
      <h3>{{ t('diagnostics') }}</h3>
      <v-text-field
        v-model="query"
        :label="t('filter')"
        hide-details
        clearable
      />
      <v-table>
        <thead><tr><th>{{ t('Client') }}</th><th>{{ t('Reserved') }}</th><th>{{ t('Routed') }}</th><th>{{ t('Idle') }}</th><th>{{ t('longest') }}</th></tr></thead>
        <tbody>
          <tr
            v-for="c in clients"
            :key="c.User"
            :class="{'text-warning':c.Reserved!==c.Routed}"
          >
            <td>{{ c.User }}</td><td>{{ c.Reserved }}</td><td>{{ c.Routed }}</td><td>{{ c.Idle }}</td><td>{{ t('minute',{n:Math.floor(c.OldestIdle/60)}) }}</td>
          </tr>
        </tbody>
      </v-table>
    </template>
  </section>
</template>
<script setup lang="ts">
import {computed,onMounted,onUnmounted,ref} from 'vue'
import {usePulseLocale} from '@/locales/pulse'
import Http from '@/plugins/httputil'
import Networks from '@/components/pulse/Networks.vue'
const {t,label}=usePulseLocale()
const section=ref('live')
const networks=ref<InstanceType<typeof Networks>>()
const keys=['TCP','UDP','Idle','Mismatches','Opened','Early'] as const
type Key=typeof keys[number]
type Row=Record<Key,number>
interface Pulse { Running:boolean,History:(Row&{Time:number})[],Inbounds:(Row&{Inbound:string,Up:number,Down:number,Early:number,Opened:number})[],Clients:{User:string,Reserved:number,Routed:number,Idle:number,OldestIdle:number}[] }
const data=ref<Pulse>()
const query=ref('')
const windowSize=ref(120)
const clients=computed(()=>(data.value?.Clients||[]).filter(c=>c.User.toLowerCase().includes((query.value||'').toLowerCase())).sort((a,b)=>b.Idle-a.Idle||a.User.localeCompare(b.User)))
const samples=computed(()=>data.value?.History?.filter((s,_,a)=>s.Time>a[a.length-1].Time-windowSize.value*30)||[])
function points(key:Key){
 const a=samples.value.map(s=>s[key])
 const max=Math.max(1,...a)
 return a.map((n,i)=>[i*220/Math.max(1,a.length-1),47-44*n/max].join(',')).join(' ')
}
async function load(){
 if(document.hidden)return
 if(networks.value)void networks.value.load()
 const r=await Http.get<Pulse>('api/pulse')
 if(r.success)data.value=r.obj
}
let timer:number
onMounted(()=>{load();timer=window.setInterval(load,30000)})
onUnmounted(()=>clearInterval(timer))
</script>
<style scoped>
.pulse{display:grid;gap:18px;grid-template-columns:minmax(0,1fr);padding:clamp(10px,2vw,28px)}
.tabs{justify-self:start;max-width:100%}
header{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.metrics{display:grid;gap:14px;grid-template-columns:repeat(auto-fit,minmax(min(150px,100%),1fr))}
svg{width:100%;color:rgb(var(--v-theme-primary))}
small,p{opacity:.82}
</style>
