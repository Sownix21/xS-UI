<template>
  <div
    v-if="config"
    class="center-form"
  >
    <FormatMask
      v-model="config.Disabled"
      global
    />
    <v-switch
      v-model="config.Browser"
      hide-details
      :label="$t('release.browser')"
    />
    <v-switch
      v-model="config.Profile"
      hide-details
      :label="$t('release.profile')"
    />
    <p>{{ $t('release.privacy') }}</p>
    <h3>{{ $t('release.appCenter') }}</h3>
    <p>{{ $t('release.controlHint') }}</p>
    <details
      v-for="(app,index) in config.Apps"
      :key="app.ID"
    >
      <summary>{{ app.Enabled ? '●' : '○' }} {{ app.Name }} · {{ app.Format }}</summary>
      <div class="toggles">
        <v-switch
          v-for="k in flags"
          v-show="k !== 'Open' || index>1"
          :key="k"
          v-model="app[k]"
          hide-details
          :label="$t('release.'+k)"
        />
      </div>
      <v-alert
        v-if="app.Enabled && !app.Open && !app.Copy && !app.QR"
        type="warning"
      >
        {{ $t('release.noneEligible') }}
      </v-alert>
      <div class="fields">
        <v-text-field
          v-model.number="app.Rank"
          type="number"
          min="0"
          max="999"
          :label="$t('release.rank')"
        />
        <v-text-field
          v-model="app.Minimum"
          :label="$t('release.minimum')"
          maxlength="64"
        />
        <v-combobox
          v-model="app.Protocols"
          multiple
          chips
          closable-chips
          :items="protocols"
          :label="$t('release.protocols')"
        />
        <v-text-field
          v-for="os in platforms"
          :key="os"
          v-model="app.Downloads[os]"
          :label="os + ' · HTTPS'"
          dir="ltr"
        />
      </div>
      <v-textarea
        v-model="app.Guide"
        :label="$t('release.guide')"
        maxlength="4096"
        rows="2"
        auto-grow
      />
    </details>
    <v-btn
      color="primary"
      :loading="saving"
      @click="save"
    >
      {{ $t('actions.save') }}
    </v-btn>
  </div>
</template>
<script setup lang="ts">
import { onMounted,ref,computed } from 'vue'
import { push } from 'notivue'
import { i18n } from '@/locales'
import Data from '@/store/modules/data'
import { operation } from '@/plugins/operations'
import FormatMask from './FormatMask.vue'
const flags=['Enabled','Copy','QR','Open','Recommended','HWID'] as const
type App=Record<typeof flags[number],boolean>&{ID:string,Name:string,Format:string,Protocols:string[],Rank:number,Downloads:Record<string,string>,Guide:string,Minimum:string}
interface Policy {Disabled:number,Browser:boolean,Profile:boolean,Apps:App[]}
const config=ref<Policy>()
const platforms=['Android','iOS','Windows','macOS','Linux']
const protocols=computed(()=>Array.from(new Set(Data().inbounds.map(i=>i.type))))
const saving=ref(false)
onMounted(async()=>{config.value=await operation<Policy>('distribution')})
async function save(){
 saving.value=true
 try {
  if(await operation('saveDistribution',{Payload:config.value}))push.success({message:i18n.global.t('success')})
 }finally{saving.value=false}
}
</script>
<style scoped>
.center-form{display:grid;gap:.85rem;min-width:0;grid-template-columns:minmax(0,1fr)}
.center-form p{opacity:.85;font-size:.92rem}
.toggles{display:flex;gap:1rem;flex-wrap:wrap;margin-bottom:1rem}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,17rem),1fr));gap:1rem}
details{border-top:1px solid var(--edge);min-width:0}
summary{padding:1rem .2rem;cursor:pointer;font-weight:600}
</style>
