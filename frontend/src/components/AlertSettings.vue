<template>
  <OptionFields>
    <details
      v-if="config"
      class="mt-5 option-box option-form"
    >
      <summary class="font-weight-bold">
        {{ $t('release.alerts') }}
      </summary>
      <v-switch
        v-model="config.Enabled"
        :label="$t('release.Enabled')"
        hide-details
      >
        <template #append>
          <HelpTip :text="$t('release.notifyHint')" />
        </template>
      </v-switch>
      <div class="categories">
        <v-switch
          v-for="key in Object.keys(config.Categories)"
          :key="key"
          v-model="config.Categories[key]"
          hide-details
          :disabled="!config.Enabled"
          :label="$t('release.alert_'+key)"
        >
          <template #append>
            <HelpTip :text="$t('release.alert_'+key+'Help')+' '+$t('release.alertHelp')" />
          </template>
        </v-switch>
      </div>
      <div class="d-flex flex-wrap ga-3">
        <v-btn
          color="primary"
          :loading="busy"
          @click="send(false)"
        >
          {{ $t('actions.save') }}
        </v-btn>
        <v-btn
          :disabled="busy"
          @click="send(true)"
        >
          {{ $t('release.test') }}
        </v-btn>
      </div>
    </details>
  </OptionFields>
</template>
<script setup lang="ts">
import {ref,onMounted} from 'vue'
import {operation} from '@/plugins/operations'
import {push} from 'notivue'
import {i18n} from '@/locales'
type Alerts={Enabled:boolean,Categories:Record<string,boolean>}
const config=ref<Alerts>()
const busy=ref(false)
onMounted(async()=>{config.value=await operation<Alerts>('alerts')})
async function send(test:boolean){
 busy.value=true
 try{if(await operation(test?'testAlert':'saveAlerts',{Payload:config.value}))push.success({message:i18n.global.t('success')})}
 finally{busy.value=false}
}
</script>
<style scoped>
.categories{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,16rem),1fr));gap:.55rem;margin-block:1rem}
summary{cursor:pointer}
</style>
