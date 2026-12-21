<template>
  <section class="option-box public-sales">
    <div class="bar">
      <h3>{{ s.title }} <HelpTip :text="s.help" /></h3>
      <v-switch
        v-model="sales.Enabled"
        :label="$t('enable')"
        hide-details
      />
    </div>
    <div class="channels">
      <v-switch
        v-model="web"
        :label="t('publicShop')"
        hide-details
      />
      <v-switch
        v-model="sales.MiniApp"
        label="Telegram Mini App · Stars"
        hide-details
      />
      <v-switch
        v-model="sales.Telegram"
        :label="s.bot"
        hide-details
      />
    </div>
    <div
      v-if="web"
      class="settings"
    >
      <v-switch
        :model-value="sales.WebMethods===null"
        :label="s.all"
        hide-details
        @update:model-value="v=>sales.WebMethods=v?null:webMethods.map(m=>m.value)"
      />
      <v-select
        v-if="sales.WebMethods!==null"
        v-model="sales.WebMethods"
        :label="t('providers')"
        :items="webMethods"
        multiple
        chips
        hide-details
      />
    </div>
    <small v-if="web || sales.MiniApp || (sales.Telegram && sales.Stars)">{{ s.offers }}</small>
    <details
      class="group"
      :open="sales.Telegram"
    >
      <summary>{{ s.bot }}</summary>
      <div class="settings">
        <v-switch
          v-model="sales.Stars"
          label="Telegram Stars"
          hide-details
        />
        <v-switch
          v-model="bot.enabled"
          :label="t('card')"
          hide-details
        />
        <v-select
          v-model="sales.Card"
          :label="t('cards')"
          :items="cards"
          hide-details
        />
      </div>
      <small v-if="(sales.MiniApp || (sales.Telegram && sales.Stars)) && !starsEnabled">{{ s.stars }}</small>
      <div class="settings">
        <v-select
          v-model="bot.mode"
          :label="t('fulfil')"
          :items="[{title:s.manual,value:'manual'},{title:s.auto,value:'automatic'}]"
          hide-details
        />
        <v-switch
          :model-value="bot.custom_enabled"
          :label="s.custom"
          hide-details
          @update:model-value="customMode"
        >
          <template #append>
            <HelpTip :text="s.customHelp" />
          </template>
        </v-switch>
        <v-btn
          v-if="!bot.custom_enabled"
          :disabled="Object.keys(bot.plans).length>=24"
          variant="tonal"
          @click="addPlan"
        >
          {{ t('addOffer') }}
        </v-btn>
      </div>
      <small>{{ s.delivery }}</small>
      <details
        v-for="[key,p] in plans"
        :key="key"
        class="group plan"
        :open="key===latestPlan || key==='custom'"
      >
        <summary>{{ p.title || t('new') }} · {{ key==='custom' ? s.custom : p.price+' '+p.currency }} {{ !p.active ? '⏸' : '' }}</summary>
        <div class="settings">
          <v-text-field
            v-model="p.title"
            :label="t('title')"
            maxlength="64"
            hide-details
          />
          <v-select
            v-model="p.currency"
            :label="s.currency"
            :items="['TOMAN','USD','RUB','CNY']"
            hide-details
          />
          <template v-if="key==='custom'">
            <v-text-field
              v-for="k in customFields"
              :key="k"
              v-model.number="p[k]"
              :label="s[k]"
              type="number"
              min="0"
              hide-details
            />
          </template>
          <v-text-field
            v-else
            v-model.number="p.price"
            :label="t('price')"
            type="number"
            min="1"
            hide-details
          />
          <v-text-field
            v-if="key!=='custom' || !p.price_day"
            v-model.number="p.days"
            type="number"
            min="1"
            max="3650"
            :label="t('days')"
            hide-details
          />
          <v-text-field
            v-if="key!=='custom' || !p.price_gb"
            :model-value="p.volume / (2**30)"
            type="number"
            min="0"
            :label="t('quota')"
            hide-details
            @update:model-value="v=>p.volume=Math.round(Number(v)*(2**30))"
          />
          <v-select
            v-model="p.inbounds"
            :items="inbounds"
            multiple
            chips
            :label="t('inbounds')"
            hide-details
          />
          <v-switch
            v-if="key!=='custom'"
            v-model="p.active"
            :label="$t('enable')"
            hide-details
          />
          <v-switch
            v-model="p.delayed"
            :label="$t('ops.firstUse')"
            hide-details
            @update:model-value="v=>{if(v)p.reset_days=0}"
          />
          <v-text-field
            v-if="key!=='custom' && !p.delayed"
            v-model.number="p.reset_days"
            :label="$t('ops.ResetDays')"
            type="number"
            min="0"
            hide-details
          />
        </div>
        <details class="limits">
          <summary>{{ $t('ops.plan') }}</summary>
          <div class="settings">
            <v-text-field
              v-for="k in limitFields"
              :key="k"
              v-model.number="p[k]"
              :label="$t('client.'+k)"
              type="number"
              min="0"
              hide-details
            >
              <template #append>
                <HelpTip :text="$t('release.'+k+'Help')" />
              </template>
            </v-text-field>
            <v-switch
              v-if="p.deviceLimit"
              v-model="p.deviceStrict"
              :label="$t('ops.strict')"
              hide-details
            />
            <v-text-field
              v-for="k in textFields"
              :key="k"
              v-model="p[k]"
              :maxlength="k==='desc'?256:128"
              :label="$t('client.'+k)"
              hide-details
            />
          </div>
        </details>
        <v-btn
          v-if="key!=='custom'"
          variant="text"
          color="error"
          @click="delete bot.plans[key]"
        >
          {{ t('removeOffer') }}
        </v-btn>
      </details>
    </details>
    <div class="bar">
      <v-btn
        color="primary"
        :loading="busy"
        @click="$emit('save')"
      >
        {{ t('save') }}
      </v-btn>
    </div>
    <details class="group">
      <summary>{{ s.orders }} · {{ orders.length }}</summary>
      <div class="bar">
        <small>{{ s.review }}</small>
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
      </div>
      <v-btn
        v-if="orders.length>shown"
        variant="text"
        @click="shown+=20"
      >
        {{ s.more }}
      </v-btn>
    </details>
  </section>
</template>
<script setup lang="ts">
import { computed,ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { payMessages } from '@/locales/pay'
import { salesMessages } from '@/locales/publicSales'
import { emptyPlan,type Sales,type SalesOrder } from '@/types/publicSales'
const { t,locale } = useI18n({useScope:'local',messages:payMessages})
const s=computed(()=>salesMessages[locale.value] ?? salesMessages.en)
const sales=defineModel<Sales>({required:true})
const web=defineModel<boolean>('web',{required:true})
defineEmits<{ refresh: [], save: [] }>()
const props=defineProps<{
  inbounds: {title:string,value:number}[]
  cards: {Number:string,Holder:string}[]
  webMethods: {title:string,value:string}[]
  busy: boolean
  starsEnabled: boolean
  ledger?: Record<string,SalesOrder>|null
}>()
const bot=computed(()=>sales.value.Bot)
const customFields=['price_gb','price_day','max_gb','max_days'] as const
const limitFields=['ipLimit','connectionLimit','deviceLimit','uploadMbps','downloadMbps'] as const
const textFields=['group','desc','remark'] as const
const cards=computed(()=>[{title:s.value.legacy,value:''},...props.cards.filter(c=>c.Number).map(c=>({title:c.Holder+' · '+c.Number.slice(-4),value:c.Number}))])
const plans=computed(()=>Object.entries(bot.value.custom_enabled && bot.value.custom ? {custom:bot.value.custom}:bot.value.plans))
const shown=ref(20)
const latestPlan=ref('')
const attention=(o:SalesOrder)=>Number(!['fulfilled','rejected','cancelled'].includes(o.status) || (!o.notified && o.status!=='cancelled'))
const orders=computed(()=>Object.entries(props.ledger??{}).sort(([,a],[,b])=>attention(b)-attention(a)||b.created-a.created))
function customMode(v:boolean|null){
  if(v && !bot.value.custom) bot.value.custom={...emptyPlan(),title:s.value.custom}
  bot.value.custom_enabled=!!v
}
function addPlan(){
  const key=Array.from(crypto.getRandomValues(new Uint8Array(8)),n=>n.toString(16).padStart(2,'0')).join('')
  latestPlan.value=key
  bot.value.plans[key]={...emptyPlan(),price:0}
}
</script>
<style scoped>
.public-sales { display:grid;gap:12px;min-width:0;grid-template-columns:minmax(0,1fr) }
.bar,.order { display:flex;align-items:center;gap:10px;justify-content:space-between;flex-wrap:wrap }
.bar .v-switch { flex:0 1 auto }
.channels,.settings { display:grid;align-items:center;grid-template-columns:repeat(auto-fit,minmax(min(100%,210px),1fr));gap:10px 16px }
.channels { padding-inline:12px;border-radius:16px;background:rgba(var(--v-theme-primary),.07) }
.group { padding:12px 16px;border:1px solid var(--edge);border-radius:18px;background:rgba(var(--v-theme-on-surface),.03) }
summary { cursor:pointer;font-weight:600;overflow-wrap:anywhere;line-height:1.6 }
.settings,.limits,.plan,.order,details[open]>summary { margin-block:10px }
.order { padding-top:12px;border-top:1px solid var(--edge);font-size:.9rem }
small { color:var(--quiet);line-height:1.55 }
</style>
