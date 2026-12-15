<template>
  <div class="trend">
    <strong>{{ title }} · {{ t('History') }}</strong>
    <p
      v-if="failed"
      role="alert"
    >
      {{ t('loadError') }}
    </p>
    <p v-else-if="!rows.length">
      {{ t('empty') }}
    </p>
    <template v-else>
      <svg
        viewBox="0 0 640 140"
        preserveAspectRatio="none"
        role="img"
        :aria-label="title"
        dir="ltr"
      >
        <path
          d="M0 10H640M0 70H640M0 130H640"
          stroke="currentColor"
          opacity=".18"
        />
        <g
          v-for="p in rows"
          :key="p.Time"
        >
          <title>{{ time(p.Time) }} · {{ t('Closed') }} {{ p.Closed }} · {{ t('Early') }} {{ p.Early }}</title>
          <rect
            v-if="p.Closed"
            :x="x(p)"
            :width="width"
            :height="120*p.Replied/p.Closed"
            :y="130-120*p.Replied/p.Closed"
            rx="1"
            fill="rgb(var(--v-theme-primary))"
          />
          <rect
            v-if="p.Early"
            :x="x(p)"
            :width="width"
            :height="120*p.Early/p.Closed"
            y="10"
            rx="1"
            fill="rgb(var(--v-theme-warning))"
          />
        </g>
      </svg>
      <div
        class="axis"
        dir="ltr"
      >
        <small>{{ time(start) }}</small><small>{{ time(end) }}</small>
      </div>
      <input
        v-model.number="index"
        type="range"
        dir="ltr"
        min="0"
        :max="rows.length-1"
        :aria-label="t('History')"
        :aria-valuetext="time(current.Time)"
      >
      <small aria-live="polite">{{ time(current.Time) }} · {{ t('Closed') }} {{ current.Closed }} ·
        <b class="text-primary">{{ t('download') }} <bdi>{{ percent(current.Replied,current.Closed) }}</bdi></b> ·
        <b class="text-warning">{{ t('Early') }} <bdi>{{ percent(current.Early,current.Closed) }}</bdi></b>
      </small>
    </template>
  </div>
</template>
<script setup lang="ts">
import {computed,ref,watch} from 'vue'
import Http from '@/plugins/httputil'
import {usePulseLocale} from '@/locales/pulse'
import {percent} from './metrics'
const {t,time}=usePulseLocale()
const props=defineProps<{asn:number,hours:number,inbound:string,protocol:string,title:string,end:number}>()
interface Point {Time:number,Closed:number,Replied:number,Early:number}
const rows=ref<Point[]>([])
const index=ref(0),failed=ref(false)
const current=computed(()=>rows.value[index.value])
const start=computed(()=>props.end-props.hours*3600)
const width=computed(()=>Math.max(1,640*Math.ceil(props.hours/24)/(props.hours*12)-1))
const x=(p:Point)=>Math.max(0,640*(p.Time-start.value)/(props.hours*3600))
watch(()=>({...props}),async({asn,hours,inbound,protocol},_,cleanup)=>{
 let stale=false
 cleanup(()=>{stale=true})
 rows.value=[]
 const r=await Http.get<Point[]>('api/pulseTrend',{asn,hours,inbound,protocol})
 if(stale)return
 failed.value=!r.success
 rows.value=r.success?r.obj:[]
 index.value=Math.max(0,rows.value.length-1)
},{immediate:true})
</script>
<style scoped>
.trend{padding:16px;border:1px solid rgba(var(--v-theme-on-surface),.15);border-radius:20px;display:grid;grid-template-columns:minmax(0,1fr);gap:10px;overflow-wrap:anywhere}
svg,input{width:100%;accent-color:rgb(var(--v-theme-primary))}
svg{height:150px}.axis{display:flex;justify-content:space-between;gap:12px}
</style>