<template>
  <v-btn
    size="small"
    variant="text"
    @click="manage()"
  >
    {{ $t('client.deviceLimit') }} · {{ limit }}
  </v-btn>
  <v-dialog
    v-model="open"
    max-width="620"
  >
    <v-card class="pa-5">
      <v-card-title>{{ name }} · {{ devices.length }}/{{ limit }}</v-card-title>
      <p>{{ $t('ops.forgetHint') }}</p>
      <p>{{ $t(strict?'ops.strict':'ops.compat') }}</p>
      <v-alert
        v-if="missing"
        variant="tonal"
        type="warning"
      >
        {{ $t('ops.missing') }} · {{ date(missing) }}
      </v-alert>
      <v-list>
        <v-list-item
          v-for="d in devices"
          :key="d.ID"
        >
          <strong>{{ d.Label || d.App }} · {{ d.System }}</strong>
          <div>{{ d.App }} · {{ d.IP }}</div>
          <small>{{ $t('ops.first') }} · {{ date(d.First) }}<br>{{ $t('ops.fetch') }} · {{ date(d.Last) }} (×{{ d.Fetches }})</small>
          <v-alert
            v-if="d.ChangedAt"
            variant="tonal"
            type="warning"
          >
            {{ $t('ops.changed') }} · {{ date(d.ChangedAt) }}
          </v-alert>
          <v-btn
            size="small"
            @click="manage(d.ID)"
          >
            {{ $t('ops.forget') }}
          </v-btn>
        </v-list-item>
      </v-list>
      <v-card-actions>
        <v-btn
          v-if="devices.length"
          color="error"
          @click="manage(0)"
        >
          {{ $t('ops.all') }}
        </v-btn><v-btn @click="open=false">
          {{ $t('actions.close') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
<script setup lang="ts">
import {i18n,locale} from '@/locales'
import {ref} from 'vue'
import {operation} from '@/plugins/operations'
const props=defineProps<{id:number,name:string,limit:number}>()
const open=ref(false)
type Device={ID:number,Label:string,App:string,System:string,IP:string,First:number,Last:number,ChangedAt:number,Fetches:number}
const strict=ref(false),missing=ref(0)
const date=(v:number)=>new Date(v*1000).toLocaleString(locale)
const devices=ref<Device[]>([])
async function manage(Device?:number){
 if(Device!==undefined){
 if(!window.confirm(i18n.global.t(Device?'ops.forget':'ops.all')+'?'))return
 await operation(Device?'forget':'reset',{Client:props.id,Device})
 }
 const result=await operation<{items:Device[],strict:boolean,missing:number}>('deviceInfo',{Client:props.id})
 if(result){devices.value=result.items||[];missing.value=result.missing;strict.value=result.strict;open.value=true}
}
</script>
