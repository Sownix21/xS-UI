<template>
  <details class="group">
    <summary>{{ s.orders }} · {{ orders.length }}</summary>
    <div class="bar">
      <HelpTip :text="s.review" />
      <v-btn
        variant="tonal"
        @click="$emit('refresh')"
      >
        {{ t('refresh') }}
      </v-btn>
    </div>
    <div
      v-for="[id,o] in orders.slice(0,shown)"
      :key="id"
      class="order"
    >
      <strong>{{ o.plan.title }} · {{ o.plan.price }} {{ o.plan.currency }}</strong>
      <span>{{ s.states[o.status] || o.status }} {{ o.client_id ? '· #'+o.client_id : '' }}</span>
      <small>{{ new Date(o.created*1000).toLocaleString() }} · Telegram {{ o.user_id }}</small>
      <code>{{ id }}</code>
      <v-btn
        variant="tonal"
        :disabled="busy"
        @click="job('show',id)"
      >
        Telegram · {{ t('receipt') }}
      </v-btn>
      <template v-if="o.status==='pending'">
        <v-btn
          v-for="k in ['approve','reject']"
          :key="k"
          :disabled="busy||queued.has(id)"
          @click="job(k,id)"
        >
          {{ t(k) }}
        </v-btn>
        <small v-if="queued.has(id)">{{ cm('sync') }} …</small>
      </template>
    </div>
    <v-btn
      v-if="orders.length>shown"
      variant="text"
      @click="shown+=20"
    >
      {{ s.more }}
    </v-btn>
  </details>
</template>
<script setup lang="ts">
import {computed,ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {payMessages} from '@/locales/pay'
import {salesMessages} from '@/locales/publicSales'
import {cm} from '@/locales/commerce'
import {operation} from '@/plugins/operations'
import type {SalesOrder} from '@/types/publicSales'
const {t,locale}=useI18n({useScope:'local',messages:payMessages})
const s=computed(()=>salesMessages[locale.value]??salesMessages.en)
const props=defineProps<{ledger:Record<string,SalesOrder>}>()
const emit=defineEmits<{refresh:[]}>()
const busy=ref(false),queued=ref(new Set<string>())
const shown=ref(20)
const attention=(o:SalesOrder)=>Number(!['fulfilled','rejected','cancelled'].includes(o.status) || (!o.notified && o.status!=='cancelled'))
const orders=computed(()=>Object.entries(props.ledger??{}).sort(([,a],[,b])=>attention(b)-attention(a)||b.created-a.created))
async function job(Mode:string,ID:string){
 if(Mode!=='show'&&!confirm(t(Mode==='approve'?'confirm':'deny')+' · '+ID+'?'))return
 busy.value=true
 try{
 if(await operation('botJob',{Mode,ID})){
 if(Mode!=='show')queued.value.add(ID)
 setTimeout(()=>emit('refresh'),1600)
 }
 }finally{busy.value=false}
}
</script>
<style scoped>
.order,.bar{display:flex;align-items:center;gap:10px;flex-wrap:wrap;padding:12px 0}
.order{border-top:1px solid var(--edge);font-size:.9rem;overflow-wrap:anywhere}
</style>
