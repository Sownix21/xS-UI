<template>
  <details
    class="pa-4"
    @toggle="load"
  >
    <summary>{{ $t('ops.security') }}</summary>
    <div
      v-if="state"
      class="security"
    >
      <h3>{{ $t('ops.factor') }}</h3>
      <v-btn
        v-if="!state.factor&&!secret"
        @click="enroll"
      >
        {{ $t('ops.enroll') }}
      </v-btn>
      <template v-if="secret||state.factor">
        <p v-if="secret">
          {{ $t('ops.key') }} <code>{{ secret }}</code>
        </p>
        <v-text-field
          v-model="password"
          :label="$t('ops.password')"
          type="password"
          autocomplete="current-password"
        />
        <v-text-field
          v-model="code"
          :label="$t('ops.code')"
          autocomplete="one-time-code"
        />
        <v-btn
          :disabled="!code||!password"
          @click="submit"
        >
          {{ $t(state.factor?'ops.disable':'ops.enable') }}
        </v-btn>
      </template>
      <v-alert
        v-if="codes.length"
        closable
        @click:close="codes=[]"
      >
        {{ $t('ops.codes') }}<pre>{{ codes.join('\n') }}</pre>
      </v-alert>
      <h3>{{ $t('ops.sessions') }}</h3>
      <div
        v-for="s in state.logins"
        :key="s.ID"
      >
        <strong>{{ s.IP }}</strong> · {{ new Date(s.Seen*1000).toLocaleString() }}<br>
        <small>{{ s.Agent }}</small>
        <v-btn
          v-if="s.ID!==state.current"
          @click="revoke(s.ID)"
        >
          {{ $t('ops.signout') }}
        </v-btn><v-chip v-else>
          {{ $t('ops.current') }}
        </v-chip>
      </div>
      <h3>{{ $t('ops.events') }}</h3>
      <small
        v-for="e in state.events"
        :key="e.ID"
      >{{ new Date(e.Created*1000).toLocaleString() }} · {{ e.Kind }} · {{ e.Detail }}</small>
    </div>
  </details>
</template>
<script setup lang="ts">
import {ref} from 'vue'
import {operation} from '@/plugins/operations'
interface Status {factor:boolean,current:string,logins:{ID:string,IP:string,Seen:number,Agent:string}[],events:{ID:number,Created:number,Kind:string,Detail:string}[]}
const state=ref<Status>()
const secret=ref(''),code=ref(''),password=ref(''),codes=ref<string[]>([])
async function load(){state.value=await operation<Status>('status')}
async function enroll(){secret.value=await operation<string>('secret')||''}
async function revoke(ID:string){await operation('revoke',{ID});await load()}
async function submit(){
 const result=await operation<string[]>(state.value?.factor?'disable':'enable',{Password:password.value,Code:code.value.trim(),Secret:secret.value})
 code.value=password.value=''
 if(result!==undefined){codes.value=result||[];secret.value='';await load()}
}
</script>
<style scoped>
.security{display:grid;gap:12px;overflow-wrap:anywhere;padding-block:16px}
summary{cursor:pointer;font-weight:600}
</style>
