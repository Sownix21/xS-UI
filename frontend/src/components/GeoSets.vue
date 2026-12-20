<template>
  <OptionFields>
    <details
      ref="panel"
      class="my-4 option-box option-form"
      @toggle="onToggle"
    >
      <summary class="font-weight-bold">
        {{ $t('release.geo') }}
      </summary>
      <HelpTip :text="$t('release.geoHint')" />
      <v-btn
        variant="text"
        :disabled="busy"
        @click="run('geoStatus')"
      >
        {{ $t('release.reload') }}
      </v-btn>
      <p v-if="sets && !Object.keys(sets).length">
        {{ $t('release.noSets') }}
      </p>
      <article
        v-for="(item,tag) in sets"
        :key="tag"
      >
        <div>
          <b>{{ tag }}</b> · {{ (item.Bytes/1024).toFixed(1) }} KiB
          <p>{{ $t('pages.rules') }} {{ references(route.rules,tag) }} · DNS {{ references(dns,tag) }}</p>
          <p>{{ $t('release.successAt') }} · {{ item.Success?new Date(item.Success*1000).toLocaleString():'—' }}</p>
          <p
            v-if="item.Error"
            class="text-error"
            role="alert"
          >
            {{ item.Error }}
          </p>
        </div>
        <v-switch
          v-model="item.Auto"
          :label="$t('release.auto')"
          hide-details
        >
          <template #append>
            <HelpTip :text="$t('release.autoHelp')" />
          </template>
        </v-switch>
        <v-text-field
          v-model.number="item.Hours"
          style="flex:0 1 11rem"
          hide-details
          type="number"
          min="1"
          max="720"
          :label="$t('release.hours')"
        >
          <template #append>
            <HelpTip :text="$t('release.hoursHelp')" />
          </template>
        </v-text-field>
        <v-btn
          :disabled="busy"
          @click="run('geoSave',tag,item)"
        >
          {{ $t('actions.save') }}
        </v-btn>
        <v-btn
          :disabled="busy"
          color="primary"
          @click="run('geoRefresh',tag,item)"
        >
          {{ $t('release.refresh') }}
        </v-btn>
        <v-btn
          v-if="item.Previous"
          :disabled="busy"
          @click="run('geoRollback',tag,item)"
        >
          {{ $t('release.undo') }}
        </v-btn>
      </article>
    </details>
  </OptionFields>
</template>
<script setup lang="ts">
import {ref,watch,nextTick} from 'vue'
import {operation} from '@/plugins/operations'
import router from '@/router'
import {push} from 'notivue'
import {i18n} from '@/locales'
defineProps<{route:{rules?:unknown},dns?:unknown}>()
type Status={Bytes:number,Success:number,Error:string,Auto:boolean,Hours:number,Previous:boolean}
const panel=ref<HTMLDetailsElement>()
const sets=ref<Record<string,Status>>()
const busy=ref(false)
function references(data:unknown,tag:string):number{
 if(!data||typeof data!=='object')return 0
 return Object.entries(data).reduce((n,[key,v])=>n+(key==='rule_set'?Number([v].flat().includes(tag)):references(v,tag)),0)
}
async function run(action:string,ID?:string,item?:Status){
 busy.value=true
 try{
  const response=await operation<Record<string,Status>>(action,{ID,Hours:item?.Hours,Auto:item?.Auto})
  if(response){
   if(ID && response[ID]){
    sets.value={...sets.value,[ID]:response[ID]}
    if(!response[ID].Error||action==='geoSave')push.success({message:i18n.global.t('success')})
   }else sets.value=response
  }
 }finally{busy.value=false}
}
function onToggle(){if(panel.value?.open)run('geoStatus')}
watch(()=>router.currentRoute.value.query.section,async v=>{
 if(v!=='sets')return
 await nextTick()
 if(panel.value){panel.value.open=true;panel.value.scrollIntoView({block:'center'})}
},{immediate:true})
</script>
<style scoped>
summary{cursor:pointer}
article{display:flex;align-items:center;gap:1rem;flex-wrap:wrap;padding-block:1rem;border-top:1px solid var(--edge);overflow-wrap:anywhere}
article>div:first-child{flex:1 1 16rem}
</style>
