<template>
  <div class="geo">
    <div class="tools">
      <strong>{{ t('map') }}</strong>
      <v-spacer />
      <v-btn-toggle
        v-model="metric"
        mandatory
        density="compact"
        color="primary"
        variant="tonal"
      >
        <v-btn
          v-for="item in choices"
          :key="item"
          :value="item"
        >
          {{ t(item) }}
        </v-btn>
      </v-btn-toggle>
    </div>
    <div
      class="map"
      dir="ltr"
    >
      <svg
        :viewBox="bounds"
        role="group"
        :aria-label="t('map')"
      >
        <path
          :d="land"
          fill="currentColor"
          opacity=".18"
          fill-rule="evenodd"
        />
        <g
          v-for="cell in cells"
          :key="cell.label"
          :transform="'translate('+cell.x+' '+cell.y+')'"
          role="button"
          tabindex="0"
          :aria-label="description(cell)"
          :aria-pressed="selected===cell.label"
          @click="toggle(cell.label)"
          @keydown.enter.prevent="toggle(cell.label)"
          @keydown.space.prevent="toggle(cell.label)"
        >
          <title>{{ description(cell) }}</title>
          <circle
            :r="(39+cell.intensity*65)*scale"
            :fill="color(cell.intensity)"
            opacity=".18"
          />
          <circle
            :r="(16+cell.intensity*27)*scale"
            :fill="color(cell.intensity)"
            opacity=".55"
          />
          <circle
            :r="(8+cell.intensity*12)*scale"
            :fill="color(cell.intensity)"
            stroke="currentColor"
            :stroke-width="scale*2"
          />
          <text
            v-if="showName(cell)"
            :font-size="scale*105"
            fill="currentColor"
            :y="cell.y>view[1]+view[3]/2?-130*scale:180*scale"
            text-anchor="middle"
            pointer-events="none"
          >
            {{ cell.name }}
          </text>
        </g>
      </svg>
      <p v-if="!cells.length">
        {{ t('noMap') }}
      </p>
    </div>
    <div class="tools">
      <small>{{ t('low') }} <i /> {{ t('high') }}</small>
      <v-spacer />
      <v-btn
        size="small"
        variant="tonal"
        @click="world=!world"
      >
        {{ world?t('fit'):t('world') }}
      </v-btn>
    </div>
    <v-autocomplete
      v-if="cells.length"
      variant="outlined"
      :model-value="selected"
      :items="cells.map(c=>({title:description(c),value:c.label}))"
      :label="t('inspect')"
      clearable
      density="compact"
      hide-details
      @update:model-value="emit('select',$event||'')"
    />
    <small>{{ t('mapHint') }}
      <a
        href="https://db-ip.com"
        rel="noopener noreferrer"
        target="_blank"
      >IP Geolocation by DB-IP</a> ·
      <a
        href="https://www.naturalearthdata.com/"
        rel="noopener noreferrer"
        target="_blank"
      >Natural Earth</a>
    </small>
  </div>
</template>

<script setup lang="ts">
import {computed,ref,watch} from 'vue'
import {usePulseLocale} from '@/locales/pulse'
import {heatCells, type PathRow} from './metrics'
// Simplified equirectangular paths from Natural Earth 1:110m land, public domain.
import land from '@/assets/pulse-land.txt?raw'
const {t}=usePulseLocale()
const props=defineProps<{rows:PathRow[],selected:string}>()
const emit=defineEmits<{select:[value:string]}>()
const world=ref(false)
const choices=['Opened','Early','Traffic'] as const
const metric=ref<typeof choices[number]>('Opened')
const cells=computed(()=>heatCells(props.rows,metric.value))
type Cell=ReturnType<typeof heatCells>[number]
const focus=computed(()=>cells.value.find(c=>c.label===props.selected))
watch(focus, current=>{if (!current && props.selected) emit('select','')})
function description(c:Cell){
  return [c.name, c.label+'°',t('Opened')+' '+c.Opened, t('Early')+' '+c.Early, ((c.Up+c.Down)/1048576).toFixed(1)+' MiB'].join(' · ')
}
function toggle(label:string){
  world.value=false
  emit('select',props.selected===label?'':label)
}
function color(n:number){return n>.78?'#ff9651':n>.45?'#f4cc62':'#39c5bd'}
const view=computed(()=>{
  if(world.value || !cells.value.length) return [0,0,3600,1800]
  const points=focus.value?[focus.value]:cells.value
  let left=3600,right=0,top=1800,bottom=0
  for(const p of points){
    left=Math.min(p.x,left);right=Math.max(p.x,right)
    top=Math.min(top,p.y);bottom=Math.max(bottom,p.y)
  }
  const w=Math.min(3600,Math.max(focus.value?200:410,(right-left)*1.55,(bottom-top)*2.8))
  return [Math.max(0,Math.min(3600-w,(right+left-w)/2)),Math.max(0,Math.min(1800-w/2,(bottom+top-w/2)/2)),w,w/2]
})
function showName(cell:Cell){
  if (world.value) return false
  if (focus.value) return focus.value===cell
  if(cells.value.length>5)return false
  return cells.value.every(c=> c===cell||Math.abs(c.x-cell.x)>scale.value*900||Math.abs(c.y-cell.y)>scale.value*310)
}
const bounds=computed(()=>view.value.join(' '))
const scale=computed(()=>view.value[2]/3600)
</script>
<style scoped>
.geo{display:grid;grid-template-columns:minmax(0,1fr);min-width:0;gap:12px}
.geo .v-btn-toggle{max-width:100%;height:auto;flex-wrap:wrap;gap:3px;justify-content:center}
.geo .v-btn-toggle .v-btn{min-width:0;padding-inline:8px;min-height:36px;font-size:.81rem}
.map{position:relative;overflow:hidden;border-radius:22px;border:1px solid rgba(var(--v-theme-on-surface),.13);background:radial-gradient(ellipse at 50% 35%,rgba(var(--v-theme-primary),.09),transparent),rgba(var(--v-theme-surface),.22)}
.map p{position:absolute;inset:30% 5% auto;text-align:center;padding:10px;background:rgba(var(--v-theme-surface),.86);border-radius:16px}
.tools{display:flex;align-items:center;gap:8px;flex-wrap:wrap}
svg{display:block;width:100%;aspect-ratio:2}
g{cursor:pointer;outline:none}
text{paint-order:stroke;stroke:rgb(var(--v-theme-surface));stroke-width:3px;vector-effect:non-scaling-stroke}
g:hover circle:last-of-type,g:focus-visible circle:last-of-type,g[aria-pressed=true] circle:last-of-type{stroke-width:3px;vector-effect:non-scaling-stroke}
small{line-height:1.55}small i{display:inline-block;height:7px;width:62px;border-radius:9px;background:linear-gradient(90deg,#39c5bd,#f4cc62,#ff9651)}
a{color:rgb(var(--v-theme-primary))}
</style>
