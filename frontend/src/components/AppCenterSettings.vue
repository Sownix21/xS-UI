<template>
  <OptionFields>
    <div
      v-if="config"
      class="center-form option-form"
    >
      <section class="option-box">
        <FormatMask
          v-model="config.Disabled"
          global
        />
        <div class="option-grid discovery">
          <v-switch
            v-model="config.Browser"
            hide-details
            :label="$t('release.browser')"
          >
            <template #append>
              <HelpTip :text="$t('release.browserHelp')" />
            </template>
          </v-switch>
          <v-switch
            v-model="config.Profile"
            hide-details
            :label="$t('release.profile')"
          >
            <template #append>
              <HelpTip :text="$t('release.profileHelp')" />
            </template>
          </v-switch>
        </div>
      </section>
      <div class="center-heading">
        <v-icon icon="mdi-apps" />
        <h3>{{ $t('release.appCenter') }}</h3>
        <HelpTip :text="$t('release.controlHint')" />
      </div>
      <details
        v-for="(app,index) in config.Apps"
        :key="app.ID"
        class="option-box"
      >
        <summary>
          <span class="app-name">
            <v-icon
              size="11"
              :color="app.Enabled ? 'primary' : undefined"
              :icon="app.Enabled ? 'mdi-circle' : 'mdi-circle-outline'"
            />
            {{ app.ID==='links' ? $t('release.plainLinks') : app.Name }}
            <small v-if="app.ID!==app.Format && ['json','links'].includes(app.Format)">
              · {{ app.Format==='json' ? 'JSON' : $t('release.plainLinks') }}
            </small>
          </span>
          <v-chip
            v-if="app.QR && !app.Copy && !app.Open"
            size="small"
            color="primary"
          >
            {{ $t('ops.scan') }}
          </v-chip>
          <v-icon
            class="chevron"
            icon="mdi-chevron-down"
          />
        </summary>
        <div class="toggles">
          <v-switch
            v-for="k in flags"
            v-show="k !== 'Open' || index>1"
            :key="k"
            v-model="app[k]"
            hide-details
            :label="$t('release.'+k)"
          >
            <template #append>
              <HelpTip :text="$t('release.'+k+'Help')" />
            </template>
          </v-switch>
        </div>
        <v-alert
          v-if="app.Enabled && !app.Open && !app.Copy && !app.QR"
          type="warning"
        >
          {{ $t('release.noneEligible') }}
        </v-alert>
        <div class="option-grid preferences">
          <v-text-field
            v-model.number="app.Rank"
            type="number"
            min="0"
            max="999"
            :label="$t('release.rank')"
          >
            <template #append>
              <HelpTip :text="$t('release.rankHelp')" />
            </template>
          </v-text-field>
          <v-text-field
            v-model="app.Minimum"
            :label="$t('release.minimum')"
            maxlength="64"
          >
            <template #append>
              <HelpTip :text="$t('release.minimumHelp')" />
            </template>
          </v-text-field>
          <v-combobox
            v-model="app.Protocols"
            multiple
            chips
            closable-chips
            :items="protocols"
            :label="$t('release.protocols')"
          >
            <template #append>
              <HelpTip :text="$t('release.protocolsHelp')" />
            </template>
          </v-combobox>
        </div>
        <div class="option-grid downloads">
          <v-text-field
            v-for="os in platforms"
            :key="os"
            v-model="app.Downloads[os]"
            :label="os + ' · HTTPS'"
            dir="ltr"
          >
            <template #append>
              <HelpTip :text="$t('release.downloadsHelp')" />
            </template>
          </v-text-field>
        </div>
        <v-textarea
          v-model="app.Guide"
          dir="auto"
          class="mt-3 app-guide-input"
          :label="$t('release.guide')"
          maxlength="4096"
          rows="2"
          auto-grow
        >
          <template #append>
            <HelpTip :text="$t('release.guideHelp')" />
          </template>
        </v-textarea>
      </details>
      <v-btn
        color="primary"
        :loading="saving"
        @click="save"
      >
        {{ $t('actions.save') }}
      </v-btn>
    </div>
  </OptionFields>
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
.center-form { display:grid; gap:10px; min-width:0; grid-template-columns:minmax(0,1fr); padding:4px; }
.center-heading,summary,.app-name { display:flex; align-items:center; gap:10px; flex-wrap:wrap; }
.center-heading { margin-top:10px; }
summary { list-style:none; }
summary::-webkit-details-marker { display:none; }
.app-name { flex:1; }
.chevron { transition:transform .2s; }
details[open] .chevron { transform:rotate(180deg); }
details[open] { border-color:rgba(var(--v-theme-primary),.4); }
.toggles { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,12rem),1fr)); gap:6px 12px; }
.preferences,.discovery { padding-top:14px; margin-top:12px; border-top:1px solid var(--edge); }
.downloads { margin-top:12px; grid-template-columns:repeat(auto-fit,minmax(min(100%,13rem),1fr)); }
.center-form > .v-btn { justify-self:start; margin-block:8px; }
.app-guide-input :deep(textarea) {unicode-bidi:plaintext;text-align:start}
</style>
