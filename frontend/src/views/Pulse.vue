<template>
  <section class="pulse">
    <header>
      <h2>Pulse</h2>
      <v-chip :color="data?.Running?'success':'warning'">
        {{ data?.Running?'Monitoring':'Awaiting core sample' }}
      </v-chip>
      <v-spacer />
      <v-btn
        icon="mdi-refresh"
        aria-label="Refresh"
        @click="load"
      />
    </header>
    <div class="metrics">
      <v-card
        v-for="key in keys"
        :key="key"
        class="pa-4"
      >
        <small>{{ key }}</small>
        <h2>{{ samples.at(-1)?.[key]??'—' }}</h2>
        <svg
          viewBox="0 0 220 50"
          role="img"
          :aria-label="key+' history'"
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
    <p>30-second samples · Up to 24 hours since startup. Idle means no observed traffic for five minutes. A reservation can precede routing. Inspect persistent differences before closing sessions.</p>
    <v-select
      v-model="windowSize"
      label="History"
      :items="[{title:'1 hour',value:120},{title:'6 hours',value:720},{title:'24 hours',value:2880}]"
      hide-details
    />
    <h3>Inbound activity</h3>
    <v-table>
      <thead>
        <tr>
          <th
            v-for="h in ['Inbound','TCP','UDP','Idle','Opened','Early exits','↑ KiB','↓ KiB']"
            :key="h"
          >
            {{ h }}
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
    <small>Early exits closed in under 10 seconds with no download. Byte counts sample open sessions only. Use Stats for billed traffic.</small>
    <h3>Client diagnostics</h3>
    <v-text-field
      v-model="query"
      label="Filter clients"
      hide-details
      clearable
    />
    <v-table>
      <thead><tr><th>Client</th><th>Reserved</th><th>Routed</th><th>Idle</th><th>Longest idle</th></tr></thead>
      <tbody>
        <tr
          v-for="c in clients"
          :key="c.User"
          :class="{'text-warning':c.Reserved!==c.Routed}"
        >
          <td>{{ c.User }}</td><td>{{ c.Reserved }}</td><td>{{ c.Routed }}</td><td>{{ c.Idle }}</td><td>{{ Math.floor(c.OldestIdle/60) }} min</td>
        </tr>
      </tbody>
    </v-table>
  </section>
</template>
<script setup lang="ts">
import {computed,onMounted,onUnmounted,ref} from 'vue'
import Http from '@/plugins/httputil'
const keys=['TCP','UDP','Idle','Mismatches','Opened','Early'] as const
type Key=typeof keys[number]
type Row=Record<Key,number>
interface Pulse { Running:boolean,History:Row[],Inbounds:(Row&{Inbound:string,Up:number,Down:number,Early:number,Opened:number})[],Clients:{User:string,Reserved:number,Routed:number,Idle:number,OldestIdle:number}[] }
const data=ref<Pulse>()
const query=ref('')
const windowSize=ref(120)
const clients=computed(()=>(data.value?.Clients||[]).filter(c=>c.User.toLowerCase().includes((query.value||'').toLowerCase())).sort((a,b)=>b.Idle-a.Idle||a.User.localeCompare(b.User)))
const samples=computed(()=>data.value?.History?.slice(-windowSize.value)||[])
function points(key:Key){
 const a=samples.value.map(s=>s[key])
 const max=Math.max(1,...a)
 return a.map((n,i)=>[i*220/Math.max(1,a.length-1),47-44*n/max].join(',')).join(' ')
}
async function load(){
 if(document.hidden)return
 const r=await Http.get<Pulse>('api/pulse')
 if(r.success)data.value=r.obj
}
let timer:number
onMounted(()=>{load();timer=window.setInterval(load,30000)})
onUnmounted(()=>clearInterval(timer))
</script>
<style scoped>
.pulse{display:grid;gap:18px;grid-template-columns:minmax(0,1fr);padding:clamp(10px,2vw,28px)}
header{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.metrics{display:grid;gap:14px;grid-template-columns:repeat(auto-fit,minmax(min(150px,100%),1fr))}
svg{width:100%;color:rgb(var(--v-theme-primary))}
small,p{opacity:.82}
</style>
