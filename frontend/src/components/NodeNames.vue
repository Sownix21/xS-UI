<template>
  <details class="node-names">
    <summary>
      {{ t('setting.nodeNames') }}
      <HelpTip :text="t('setting.nodeHelp')" />
    </summary>
    <div class="name-editor">
      <v-text-field
        :model-value="config.template"
        :label="t('setting.defaultName')"
        :error-messages="error(config.template,true)"
        hide-details="auto"
        dir="auto"
        density="compact"
        maxlength="160"
        @focus="target=-1"
        @update:model-value="update({template:$event??''})"
      />
      <div class="tokens">
        <v-btn
          v-for="variable in variables"
          :key="variable"
          size="small"
          variant="tonal"
          dir="ltr"
          @click="append(variable)"
        >
          {{ '{'+variable+'}' }}
        </v-btn>
      </div>
      <div
        v-for="(row,i) in config.overrides"
        :key="i"
        class="name-row"
      >
        <v-select
          :model-value="row.scope"
          :items="scopes"
          :label="t('type')"
          density="compact"
          hide-details
          @update:model-value="change(i,{scope:$event,key:''})"
        />
        <v-combobox
          :model-value="row.key"
          :label="row.scope==='group'?t('client.group'):t('objects.inbound')"
          :items="row.scope==='group'?groups:tags"
          density="compact"
          hide-details="auto"
          :error-messages="!row.key.trim() || config.overrides.some((o,j)=>j!==i && row.scope===o.scope && row.key===o.key) ? t('error.invalidData'):''"
          @update:model-value="change(i,{key:$event??''})"
        />
        <v-text-field
          :model-value="row.template"
          :label="t('setting.nodeNames')"
          :error-messages="error(row.template,false)"
          hide-details="auto"
          dir="auto"
          density="compact"
          maxlength="160"
          @focus="target=i"
          @update:model-value="change(i,{template:$event??''})"
        />
        <v-btn
          icon="mdi-delete-outline"
          :aria-label="t('actions.del')"
          size="small"
          variant="text"
          @click="remove(i)"
        />
      </div>
      <div>
        <v-btn
          prepend-icon="mdi-plus"
          size="small"
          variant="tonal"
          :disabled="config.overrides.length>=128"
          @click="add"
        >
          {{ t('setting.overrideName') }}
        </v-btn>
      </div>
      <div class="sample">
        <v-select
          :model-value="chosenClient?.name"
          :label="t('objects.client')"
          :items="clients.map(c=>c.name)"
          density="compact"
          hide-details
          @update:model-value="previewName=$event"
        />
        <v-select
          :model-value="chosenInbound?.tag"
          :label="t('objects.inbound')"
          :items="tags"
          density="compact"
          hide-details
          @update:model-value="previewTag=$event"
        />
        <output aria-live="polite">{{ t('setting.namePreview') }} · <bdi>{{ preview }}</bdi></output>
      </div>
    </div>
  </details>
</template>
<script setup lang="ts">
import {computed,ref} from 'vue'
import {useI18n} from 'vue-i18n'
import Data from '@/store/modules/data'
const {t}=useI18n()
interface Rule {scope:'inbound'|'group';key:string;template:string}
interface Config {template:string;overrides:Rule[]}
const model=defineModel<string>({required:true})
const props=defineProps<{prefix:boolean}>()
const config=computed<Config>(()=>{
  const raw=model.value ? JSON.parse(model.value) : {}
  return {template:raw?.template??'',overrides:raw?.overrides??[]}
})
const clients=computed(()=>Data().clients??[])
const inbounds=computed(()=>Data().inbounds??[])
const tags=computed(()=>inbounds.value.map(i=>i.tag))
const groups=computed(()=>[...new Set(clients.value.map(c=>c.group).filter(Boolean))])
const previewName=ref<string>()
const previewTag=ref<string>()
const chosenClient=computed(()=>clients.value.find(c=>c.name===previewName.value)??clients.value[0])
const chosenInbound=computed(()=>inbounds.value.find(i=>i.tag===previewTag.value)??inbounds.value[0])
const target=ref(-1)
const variables=['INBOUND','PROTOCOL','USERNAME','GROUP','REMARK','INDEX','REMAINING','EXPIRY']
const scopes=computed(()=>[{title:t('client.group'),value:'group'},{title:t('objects.inbound'),value:'inbound'}])
function update(delta:Partial<Config>){
  const next={...config.value,...delta}
  model.value=next.template||next.overrides.length?JSON.stringify(next):''
}
function change(i:number,delta:Partial<Rule>){
  update({overrides:config.value.overrides.map((r,j)=>i===j?{...r,...delta}:r)})
}
function add(){
  target.value=config.value.overrides.length
  update({overrides:[...config.value.overrides,{scope:'group',key:'',template:config.value.template||'{INBOUND}'}]})
}
function remove(i:number){
  target.value=-1
  update({overrides:config.value.overrides.filter((_,j)=>i!==j)})
}
function append(variable:string){
  const rule=config.value.overrides[target.value]
  const template=[rule?.template??config.value.template,'{'+variable+'}'].filter(Boolean).join(' ')
  if(rule)change(target.value,{template})
  else update({template})
}
function error(pattern:string,optional:boolean){
  if(!pattern&&optional)return ''
  const rest=pattern.replace(/\{([A-Z]+)\}/g,(token,key)=>variables.includes(key)?'':token)
  return rest===pattern||/[{}]/.test(rest)||[...pattern].length>160?t('error.invalidData'):''
}
const preview=computed(()=>{
  const c=chosenClient.value
  const inbound=chosenInbound.value
  if(!inbound||!c)return '—'
  const {overrides,template}=config.value
  const pattern=overrides.find(r=>r.scope==='inbound'&&r.key===inbound.tag)?.template??
    overrides.find(r=>r.scope==='group'&&r.key&&r.key===c?.group)?.template??template
  const original=(props.prefix&&c?.remark?c.remark+'-':'')+inbound.tag
  const values:Record<string,string>={
    USERNAME:c?.name??'', GROUP:c?.group??'', REMARK:c?.remark??'',
    INBOUND:inbound.tag, PROTOCOL:inbound.type==="mixed"?"socks":inbound.type, INDEX:'1',
    REMAINING:c?.volume? (Math.max(0,c.volume-(c.up||0)-(c.down||0))/2**30).toFixed(2)+' GiB':'∞',
    EXPIRY:c?.expiry&&c.expiry>0?new Date(c.expiry*1000).toISOString().slice(0,10):'∞'
  }
  return [...pattern.replace(/\{([A-Z]+)\}/g,(_,key)=>values[key]??'').replaceAll(',','，').trim()].slice(0,160).join('')||original
})
</script>
<style scoped>
.node-names {margin-block-end:20px;border:1px solid rgba(var(--v-theme-on-surface),.14);border-radius:16px;padding:12px 16px}
summary {cursor:pointer;font-weight:600;line-height:28px}
summary :deep(.option-help) {float:inline-end}
.name-editor {display:grid;gap:14px;padding-top:16px;grid-template-columns:minmax(0,1fr)}
.tokens {display:flex;flex-wrap:wrap;gap:6px}
.name-row,.sample {display:grid;grid-template-columns:minmax(0,1fr) minmax(0,1.3fr) minmax(0,2fr) auto;gap:12px;align-items:center}
.name-row {align-items:start}
.name-row > .v-btn {margin-block-start:10px}
.sample {grid-template-columns:minmax(0,1fr) minmax(0,1fr) minmax(0,2fr);overflow-wrap:anywhere}
@media(max-width:800px){.name-row,.sample {grid-template-columns:repeat(2,minmax(0,1fr))}.sample output,.name-row>:nth-child(3){grid-column:1/-1}.name-row{grid-template-columns:1fr 1fr auto}.name-row>:last-child{grid-area:1/3}}
</style>
