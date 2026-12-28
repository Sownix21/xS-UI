<template>
  <Teleport to="body">
    <button
      type="button"
      data-guide-ui
      class="guide-launch"
      :class="{ 'is-reading': inspecting }"
      :aria-label="helpText(locale, inspecting?'exit':'inspect')"
      :aria-pressed="inspecting"
      aria-keyshortcuts="F1"
      @click="inspecting=!inspecting"
    >
      <v-icon :icon="inspecting?'mdi-close-circle-outline':'mdi-help-circle-outline'" />
      <span v-if="inspecting">{{ helpText(locale, 'exit') }}</span>
    </button>
    <div
      v-if="message"
      id="panel-guide"
      ref="box"
      data-guide-ui
      role="tooltip"
      aria-live="polite"
      class="guide-message"
      :dir="locale==='fa'?'rtl':'ltr'"
      :style="position"
    >
      {{ message }}
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { helpText } from '@/locales/panelHelp'
import { inspecting, controlAt, createGuide } from './panelHelp'

const route=useRoute()
const {locale,t,te,tm}=useI18n()
const guide=computed(()=>createGuide(locale.value,key=>te(key)?t(key):'',key=>tm(key) as object))
const box=ref<HTMLElement>()
const message=ref('')
const position=ref({left:'0px',top:'0px',opacity:0})
let target:HTMLElement|undefined
let described:HTMLElement|undefined
let timer:number|undefined
let lastTouch=0

function hide() {
  window.clearTimeout(timer)
  if(described){
    const ids=(described.getAttribute('aria-describedby')||'').split(' ').filter(id=>id && id!=='panel-guide')
    if(ids.length) described.setAttribute('aria-describedby',ids.join(' '))
    else described.removeAttribute('aria-describedby')
  }
  described=target=undefined
  message.value=''
}
async function show(el:HTMLElement,content:string) {
  hide()
  if(!el.isConnected||!content)return
  target=el
  described=el.contains(document.activeElement)?document.activeElement as HTMLElement:el
  const ids=described.getAttribute('aria-describedby')||''
  described.setAttribute('aria-describedby',(ids+' panel-guide').trim())
  position.value.opacity=0
  message.value=content
  await nextTick()
  if(!box.value||target!==el)return
  const rect=el.getBoundingClientRect()
  const {width,height}=box.value.getBoundingClientRect()
  const left=Math.max(10,Math.min(innerWidth-width-10,rect.left+(rect.width-width)/2))
  const y=rect.bottom+10+height<=innerHeight?rect.bottom+10:rect.top-height-10
  position.value={left:left+'px',top:Math.max(10,Math.min(innerHeight-height-10,y))+'px',opacity:1}
}
function describe(el:HTMLElement){
  return guide.value(el,String(route.name))
}
// A Vuetify select puts aria-expanded on the nested combobox, while
// controlAt returns the surrounding field. Keep its menu unobstructed.
function expanded(el: HTMLElement) {
  return el.matches('[aria-expanded=true]') || !!el.querySelector('[aria-expanded=true]') ||
    !!el.closest('[role=option],.v-autocomplete__content,.v-select__content,.v-combobox__content')
}
function schedule(e:Event) {
  if(inspecting.value || Date.now()-lastTouch<900 || box.value?.contains(e.target as Node)) return
  const el=controlAt(e.target)
  if(el && target===el)return
  hide()
  if(!el || el.closest('.option-help,.client-ip-trigger,.v-overlay__scrim') || expanded(el))return
  if(e.type==='focusin' && !(e.target as Element).matches(':focus-visible'))return
  if(e.type==='pointerover' && ((e as PointerEvent).buttons || (e as PointerEvent).pointerType==='touch'))return
  target=el
  timer=window.setTimeout(()=>{
    // Leave existing rich Vuetify tooltips in charge on hover.
    if(target===el && !document.querySelector('.v-tooltip.v-overlay--active') && !expanded(el)) void show(el,describe(el))
  },e.type==='focusin'?450:850)
}
function leave(e:Event){
  if(inspecting.value||!target)return
  const next=(e as FocusEvent).relatedTarget as Node|null
  if(next && (target.contains(next)||box.value?.contains(next)))return
  window.clearTimeout(timer)
  timer=window.setTimeout(hide,120)
}
function pointer(e:Event){
  if(e.type==='pointerdown' && (e as PointerEvent).pointerType==='touch') lastTouch=Date.now()
  if(!(e.target instanceof Element)||e.target.closest('[data-guide-ui]'))return
  if(!inspecting.value){
    if(target && (e.type==='pointerdown'||e.type==='click'))hide()
    return
  }
  // Capture before Vuetify can open a select on mousedown or invoke a button.
  e.stopImmediatePropagation()
  if(e.cancelable && !e.type.startsWith('touch')) e.preventDefault()
  if(e.type==='click'||e.type==='pointerdown'){
    const el=controlAt(e.target)
    if(el) void show(el,describe(el))
    else hide()
  }
}
function key(e:KeyboardEvent) {
  if(e.key==='F1' || (e.key==='Escape' && (inspecting.value||message.value))){
    e.preventDefault()
    e.stopImmediatePropagation()
    if(!e.repeat) inspecting.value=e.key==='F1' && !inspecting.value
    hide()
    return
  }
  if(!inspecting.value){
    if(target && !e.ctrlKey && !e.metaKey)hide()
    return
  }
  if(e.key==='Tab' || (e.target as Element)?.closest?.('[data-guide-ui]'))return
  if(e.ctrlKey||e.metaKey||e.altKey)return
  e.preventDefault()
  e.stopImmediatePropagation()
  const el=controlAt(e.target)
  if(el)void show(el,describe(el))
}
function focus(e:Event){
  const el=controlAt(e.target)
  if(inspecting.value && el)void show(el,describe(el))
  else schedule(e)
}
function scroll(e:Event){
  if((target || message.value) && e.target!==box.value) hide()
}
watch(inspecting,async active=>{
  document.documentElement.classList.toggle('guide-reading',active)
  hide()
  if(!active)return
  await nextTick()
  const anchor=document.querySelector<HTMLElement>('.guide-launch')
  if(anchor && inspecting.value)void show(anchor,helpText(locale.value,'intro'))
})
watch([()=>route.fullPath,locale],()=>{inspecting.value=false;hide()})

const events:Record<string,(event:Event)=>void>={
  pointerover:schedule,pointerout:leave,focusin:focus,focusout:leave,scroll,resize:hide,
  input:()=>{ if(!inspecting.value && target)hide() },
  keydown:e=>key(e as KeyboardEvent),
}
for(const name of ['pointerdown','pointerup','mousedown','mouseup','touchstart','touchend','click','dblclick','auxclick','contextmenu','submit','beforeinput','dragstart'])events[name]=pointer
onMounted(()=>{
  for(const [name,fn] of Object.entries(events)) window.addEventListener(name,fn,{capture:true,passive:name.startsWith('touch')})
})
onBeforeUnmount(()=>{
  for(const [name,fn] of Object.entries(events))window.removeEventListener(name,fn,true)
  document.documentElement.classList.remove('guide-reading')
  inspecting.value=false
  hide()
})
</script>

<style>
.guide-launch,.guide-message {
  position:fixed;z-index:100000;font:inherit;color:#f5f9ff;background:#152233;
  border:1px solid #ffffff40;box-shadow:0 6px 26px #0003;
}
.guide-launch {
  display:none;align-items:center;gap:6px;justify-content:center;min-width:40px;height:40px;
  inset-inline-end:calc(50% - 20px);top:max(6px,env(safe-area-inset-top));border-radius:24px;
  font-size:14px;cursor:pointer;
}
body:has(.v-dialog.v-overlay--active,.v-navigation-drawer--active.v-navigation-drawer--temporary) .guide-launch,
body:not(:has(.panel-bar)) .guide-launch,.guide-launch.is-reading {display:flex}
.guide-launch.is-reading {inset-inline-end:12px;top:auto;bottom:max(10px,env(safe-area-inset-bottom));padding-inline:12px;background:#205aa0}
.guide-message {
  max-width:min(23rem,calc(100vw - 24px));max-height:42vh;overflow:auto;overscroll-behavior:contain;
  border-radius:15px;line-height:1.55;font-size:14px;text-align:start;padding:10px 14px;overflow-wrap:anywhere;
}
body:has(.v-theme--light) :is(.guide-message,.guide-launch:not(.is-reading)){
  background:#f7fbff;color:#122034;border-color:#1a3b6126;
}
/* Search can open a menu underneath an already visible field hint. */
html:not(.guide-reading) body:has(.v-menu.v-overlay--active :is(.v-autocomplete__content,.v-select__content,.v-combobox__content)) .guide-message { visibility: hidden; }
.guide-reading .v-tooltip {visibility:hidden}
.guide-reading :is(button,a,.v-input,.v-icon--clickable,summary,[role=button]) {cursor:help}
.guide-reading :is(.v-btn,.v-input) {pointer-events:auto}
</style>
