<template>
  <section class="commerce">
    <div class="row">
      <v-text-field
        v-model="uid"
        inputmode="numeric"
        label="Telegram ID"
        hide-details
      >
        <template #append>
          <HelpTip :text="cm('linkHelp')" />
        </template>
      </v-text-field>
      <v-btn
        :disabled="!/^\d{1,16}$/.test(uid)||busy"
        @click="job('link',Number(uid))"
      >
        {{ cm('link') }}
      </v-btn>
      <v-btn
        icon="mdi-refresh"
        :aria-label="cm('sync')"
        @click="load"
      />
    </div>
    <template v-if="data">
      <article
        v-for="u in data.Users"
        :key="u.UID"
      >
        <div class="row">
          <strong>{{ u.Username?'@'+u.Username:'' }} · {{ u.UID }} · {{ u.Language }}</strong>
          <v-btn
            :disabled="busy"
            @click="job('unlink',u.UID)"
          >
            {{ cm('unlink') }}
          </v-btn>
        </div>
        <p>{{ cm('activity') }} · {{ date(u.Last) }} · {{ cm('reminders') }} {{ u.MuteReminders?'○':'✓' }} · xS-Pay {{ u.MutePayments?'○':'✓' }}</p>
      </article>
      <div class="row">
        <span>{{ cm('wallet') }} · {{ data.Balance.toLocaleString() }} TOMAN</span>
        <span>{{ cm('renew') }} · {{ data.Renewal.Status||'—' }}</span>
        <span>{{ cm('plan') }} · {{ data.Invoices.find(i=>i.State==='delivered'&&(i.Renew||i.IssuedID))?.Title||'—' }}</span>
        <span>{{ cm('last') }} · {{ date(data.Invoices.find(i=>i.Renew&&i.State==='delivered')?.Closed) }}</span>
      </div>
      <div class="row">
        <strong>{{ cm('history') }}</strong>
        <v-btn
          v-if="data.Invoices.length"
          :disabled="busy"
          variant="tonal"
          class="clear-history"
          @click="clearHistory"
        >
          {{ cm('clearHistory') }}
        </v-btn>
        <HelpTip :text="cm('clearHelp')" />
        <span
          v-if="hiddenCount!==undefined"
          role="status"
        >{{ cm('hiddenCount') }} · {{ hiddenCount }}</span>
      </div>
      <p
        v-for="i in data.Invoices"
        :key="i.ID"
      >
        {{ date(i.CreatedAt) }} · {{ i.Title }} · {{ i.Amount }} {{ i.Currency||'TOMAN' }} · {{ i.Method }} · {{ i.State }}
      </p>
    </template>
  </section>
</template>
<script setup lang="ts">
import {ref,onMounted} from 'vue'
import {operation} from '@/plugins/operations'
import {cm} from '@/locales/commerce'
const props=defineProps<{id:number}>()
interface View {
 Balance:number,Renewal:{Status:string}
 Users:{UID:number,Username:string,Language:string,Last:number,MuteReminders:boolean,MutePayments:boolean}[]
 Invoices:{ID:string,Renew:boolean,IssuedID:number,Title:string,Closed:number,CreatedAt:number,Amount:number,Currency:string,Method:string,State:string}[]
}
const uid=ref(''),data=ref<View>(),busy=ref(false)
const date=(v?:number)=>v?new Date(v*1000).toLocaleString():'—'
async function load(){data.value=await operation<View>('clientCommerce',{Client:props.id})}
const hiddenCount=ref<number>()
async function clearHistory(){
 if(busy.value||!confirm(cm('clearHelp')))return
 busy.value=true
 try{
   hiddenCount.value=await operation<number>('clearDashboardHistory',{Client:props.id})
 }finally{busy.value=false}
}
async function job(Mode:string,Amount:number){
 if(!confirm(cm(Mode)+' · '+Amount+'?'))return
 busy.value=true
 try{
 if(await operation('botJob',{Mode,Amount,Client:props.id})){
 uid.value=''
 await new Promise(resolve=>setTimeout(resolve,1300))
 await load()
 }
 }finally{busy.value=false}
}
onMounted(load)
</script>
<style scoped>
.commerce{padding:16px;display:grid;gap:14px;overflow-wrap:anywhere}
.row{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.clear-history {white-space:normal;height:auto;min-height:40px;padding-block:6px;max-width:100%}
article{background:rgba(var(--v-theme-on-surface),.06);border-radius:14px;padding:12px}
</style>
