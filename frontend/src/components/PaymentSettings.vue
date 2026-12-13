<template>
  <div
    v-if="config"
    class="xs-pay"
  >
    <div class="line">
      <v-switch
        v-model="config.CardEnabled"
        label="Card transfer"
        hide-details
      />
      <v-switch
        v-model="config.WalletEnabled"
        label="Subscriber wallet"
        hide-details
        @update:model-value="v => { if (!v && config) config.Cashback = 0 }"
      />
      <v-btn
        color="primary"
        :loading="busy"
        @click="save"
      >
        Save payments
      </v-btn>
    </div>
    <p>Prices in toman. Verify deposits in your bank before approving. Access to a dashboard allows spending its wallet on that subscription.</p>
    <div class="line">
      <v-text-field
        v-model.number="config.Minutes"
        type="number"
        label="Invoice lifetime (minutes)"
        hide-details
      />
      <v-text-field
        v-if="config.WalletEnabled"
        v-model.number="config.Cashback"
        type="number"
        label="Card purchase cashback (%)"
        hide-details
      />
      <v-text-field
        v-if="config.WalletEnabled"
        v-model.number="config.Minimum"
        type="number"
        label="Cashback minimum"
        hide-details
      />
    </div>
    <div class="line">
      <h3>Destination cards</h3>
      <v-btn
        variant="tonal"
        @click="config.Cards.push({ Number: '', Holder: '' })"
      >
        Add card
      </v-btn>
    </div>
    <div
      v-for="(card,i) in config.Cards"
      :key="i"
      class="line"
    >
      <v-text-field
        v-model.trim="card.Number"
        label="Card number"
        maxlength="16"
        dir="ltr"
        hide-details
      />
      <v-text-field
        v-model.trim="card.Holder"
        label="Cardholder"
        hide-details
      />
      <v-btn
        icon="mdi-delete-outline"
        aria-label="Remove card"
        @click="config.Cards.splice(i,1)"
      />
    </div>
    <div
      v-if="config.CardEnabled"
      class="methods"
    >
      <v-switch
        v-model="config.SMSEnabled"
        label="Match forwarded deposits for review"
        hide-details
      />
      <template v-if="config.SMSEnabled">
        <v-switch
          v-model="config.MatchDiscount"
          label="Discount overlapping purchases by up to 20 toman for matching"
          hide-details
        />
        <p>Wallet deposits keep their full amount. An SMS never approves a payment.</p>
        <v-text-field
          v-model.trim="config.SMSKey"
          type="password"
          autocomplete="new-password"
          label="SMS bearer token · 32+ random characters"
        />
        <p>POST deposit notifications as JSON {"text":"…"} to your HTTPS subscription base + /pay/deposit. Use Authorization Bearer with this token. Only matching hints are retained.</p>
      </template>
      <v-switch
        v-model="config.AIEnabled"
        label="Offer optional OpenAI receipt analysis"
        hide-details
      />
      <v-text-field
        v-if="config.AIEnabled"
        v-model.trim="config.AIKey"
        autocomplete="new-password"
        type="password"
        label="OpenAI API key"
      />
    </div>
    <h3>Payment providers</h3>
    <v-text-field
      v-model.trim="config.Base"
      label="Public HTTPS subscription base, including path"
      placeholder="https://example.com/sub/"
      persistent-hint
      hint="Required for hosted providers and new subscriptions. Use the same public path as subscriber dashboards."
    />
    <div class="providers">
      <div
        v-for="(label,id) in methods"
        :key="id"
        class="methods"
      >
        <v-switch
          v-model="config.Gateways[id].Enabled"
          :label="label"
          hide-details
          color="primary"
        />
        <template v-if="config.Gateways[id].Enabled">
          <v-text-field
            v-if="id === 'paystar'"
            v-model.trim="config.Gateways[id].Merchant"
            label="Gateway ID"
            hide-details
          />
          <v-text-field
            v-if="id !== 'stars'"
            v-model.trim="config.Gateways[id].Key"
            :label="keyLabel(id)"
            type="password"
            autocomplete="new-password"
            hide-details
          />
          <v-text-field
            v-if="['trx','ton'].includes(id)"
            v-model.trim="config.Gateways[id].Address"
            :label="id === 'trx' ? 'TRON address' : 'TON raw address · 0:…'"
            dir="ltr"
            hide-details
          />
          <v-text-field
            v-if="rateUnits[id]"
            v-model.number="config.Gateways[id].Rate"
            type="number"
            min="1"
            :label="'Toman per ' + rateUnits[id]"
            hide-details
          />
          <small v-if="id === 'stars'">In the connected Telegram bot, use /pay for assigned clients.</small>
        </template>
      </div>
    </div>
    <p>Rates are manual. Outstanding orders keep their original price. Settle outstanding invoices before replacing credentials.</p>
    <div class="line">
      <h3>Subscriber offers</h3>
      <v-btn
        variant="tonal"
        @click="config.Offers.push({ Title: '', Amount: 0, Days: 0, GiB: 0, TopUp: false, InboundIDs: '', Renew: false })"
      >
        Add offer
      </v-btn>
    </div>
    <div
      v-for="(o,i) in config.Offers"
      :key="i"
      class="line"
    >
      <v-text-field
        v-model.trim="o.Title"
        label="Title"
        hide-details
      />
      <v-text-field
        v-model.number="o.Amount"
        type="number"
        label="Price"
        hide-details
      />
      <v-switch
        v-model="o.TopUp"
        label="Deposit"
        hide-details
        @update:model-value="v => { if (v) { o.Days = o.GiB = 0; o.Renew = false; o.InboundIDs = '' } }"
      />
      <template v-if="!o.TopUp">
        <v-select
          :model-value="o.Renew ? 'Renew' : o.InboundIDs ? 'New' : 'Add-on'"
          label="Fulfilment"
          :items="['Add-on','Renew','New']"
          hide-details
          @update:model-value="v => { o.Renew = v === 'Renew'; o.InboundIDs = v === 'New' ? ' ' : '' }"
        />
        <v-select
          v-if="o.InboundIDs"
          :model-value="o.InboundIDs.split(',').map(Number).filter(Boolean)"
          :items="inboundItems"
          label="Inbounds"
          multiple
          chips
          hide-details
          @update:model-value="ids => o.InboundIDs = ids.join(',') || ' '"
        />
        <v-text-field
          v-model.number="o.Days"
          type="number"
          :label="o.Renew || o.InboundIDs ? 'Plan days' : 'Extra days'"
          hide-details
        />
        <v-text-field
          v-model.number="o.GiB"
          type="number"
          :label="o.Renew || o.InboundIDs ? 'Quota (GiB)' : 'Extra GiB'"
          hide-details
        />
      </template>
      <v-btn
        icon="mdi-delete-outline"
        aria-label="Remove offer"
        @click="config.Offers.splice(i,1)"
      />
    </div>
    <p>Add-ons preserve usage. Renewals reset usage and set a new quota. New subscriptions use fresh credentials. Renewals and new plans need both days and GiB.</p>
    <v-divider />
    <div class="line">
      <h3>Invoices</h3>
      <v-btn
        :loading="busy"
        variant="tonal"
        @click="load(false)"
      >
        Refresh
      </v-btn>
    </div>
    <div
      v-for="inv in invoices"
      :key="inv.ID"
      class="line invoice"
    >
      <span><b>{{ inv.Name }} · {{ inv.Title }}</b><br>{{ new Date(inv.CreatedAt*1000).toLocaleString() }}</span>
      <span>{{ inv.Amount.toLocaleString() }} toman · {{ inv.Method }} {{ inv.Card.slice(-4) }}</span>
      <v-chip>{{ inv.State === 'open' && inv.Expires*1000 <= Date.now() ? 'expired' : inv.State }}</v-chip>
      <span v-if="inv.SMSMatch">Matching SMS · verify deposit</span>
      <span v-if="inv.Hint">{{ inv.Hint }}</span>
      <v-btn
        v-if="inv.HasReceipt"
        variant="tonal"
        @click="viewReceipt(inv.ID)"
      >
        Receipt
      </v-btn>
      <span v-if="inv.Claim">Claim {{ inv.Claim }}</span>
      <template v-if="inv.State === 'review'">
        <v-text-field
          v-model.trim="refs[inv.ID]"
          label="Verified bank reference"
          hide-details
        />
        <v-btn
          :disabled="busy || !refs[inv.ID]"
          color="primary"
          @click="review(inv,true)"
        >
          Approve
        </v-btn>
        <v-btn
          :disabled="busy"
          color="error"
          variant="text"
          @click="review(inv,false)"
        >
          Reject
        </v-btn>
      </template>
      <span v-else-if="inv.Reviewer">{{ inv.Reviewer }} {{ inv.BankRef }}</span>
    </div>
    <v-dialog
      :model-value="!!receipt"
      max-width="550"
      @update:model-value="closeReceipt"
    >
      <v-card>
        <v-card-actions>
          <v-btn @click="closeReceipt">
            Close receipt
          </v-btn>
        </v-card-actions>
        <img
          :src="receipt"
          alt="Bank receipt"
          style="max-width:100%"
        >
      </v-card>
    </v-dialog>
  </div>
</template>

<script lang="ts" setup>
import HttpUtils from '@/plugins/httputil'
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import Data from '@/store/modules/data'
import { push } from 'notivue'

const inboundItems = computed(() => Data().inbounds
  .filter(i => i.enable && ['mixed','socks','http','naive','shadowsocks','shadowtls','vmess','vless','anytls','trojan','hysteria','hysteria2','snell','tuic'].includes(i.type))
  .map(i => ({ title: i.tag, value: i.id })))
const methods: Record<string,string> = {
  zarinpal:'Zarinpal', zibal:'Zibal', nextpay:'NextPay', aqaye:'Aqaye Pardakht', vandar:'Vandar', paystar:'PayStar', bitpay:'BitPay.ir',
  trx:'TRON · TRX', ton:'TON', nowpayments:'NOWPayments', plisio:'Plisio', stars:'Telegram Stars',
}
const rateUnits: Record<string,string> = { trx:'TRX', ton:'TON', nowpayments:'USD', plisio:'USD', stars:'Star' }
function keyLabel(id:string) {
  return ({ zarinpal:'Merchant ID', zibal:'Merchant', aqaye:'PIN', paystar:'Signature key', trx:'TRONSCAN API key', ton:'TON Center API key' } as Record<string,string>)[id] || 'API key'
}
const receipt = ref('')
function closeReceipt() {
  if (receipt.value) URL.revokeObjectURL(receipt.value)
  receipt.value = ''
}
onBeforeUnmount(closeReceipt)
async function viewReceipt(id:string) {
  const r = await fetch('api/payments?receipt='+encodeURIComponent(id), {headers:{'X-Requested-With':'XMLHttpRequest'}})
  if (r.ok && r.headers.get('Content-Type')?.startsWith('image/jpeg')) {
    closeReceipt()
    receipt.value = URL.createObjectURL(await r.blob())
  }
}
interface Config {
  Gateways: Record<string,{ Enabled:boolean, Key:string, Merchant:string, Rate:number, Address:string }>
  Base: string
  AIEnabled:boolean
  SMSEnabled:boolean
  MatchDiscount:boolean
  AIKey:string
  SMSKey:string
  CardEnabled: boolean
  WalletEnabled: boolean
  Cashback: number
  Minutes: number
  Minimum: number
  Cards: { Number: string, Holder: string }[]
  Offers: { Title: string, Amount: number, Days: number, GiB: number, TopUp: boolean, Renew: boolean, InboundIDs: string }[]
}
interface Invoice {
  Hint:string
  HasReceipt:boolean
  SMSMatch:boolean
  ID: string
  Name: string
  Title: string
  Amount: number
  CreatedAt: number
  Expires: number
  Method: string
  State: string
  Claim: string
  Card: string
  Reviewer: string
  BankRef?: string
}
const config = ref<Config>()
const invoices = ref<Invoice[]>([])
const refs = ref<Record<string,string>>({})
const busy = ref(false)
let revision = ''
async function load(settings: boolean) {
  const { success, obj } = await HttpUtils.get<{ Config: Config, Revision: string, Invoices: Invoice[] }>('api/payments')
  if (!success || !obj) return
  if (settings) {
    obj.Config.Gateways ??= {}
    for (const id of Object.keys(methods)) {
      obj.Config.Gateways[id] ??= { Enabled:false, Key:'', Merchant:'', Rate:0, Address:'' }
    }
    config.value = obj.Config
    revision = obj.Revision
  }
  invoices.value = obj.Invoices
}
async function submit(body: object, settings: boolean) {
  busy.value = true
  try {
    const result = await HttpUtils.post('api/payments', body, { headers: { 'Content-Type': 'application/json' } })
    if (result.success) {
      push.success({ message: settings ? 'Payments saved' : 'Invoice updated' })
      await load(settings)
    }
  } finally { busy.value = false }
}
function save() {
  if (config.value && !config.value.CardEnabled) {
    config.value.AIEnabled = false
    config.value.SMSEnabled = false
  }
  return submit({ Config: config.value, Revision: revision },true) }
function review(i: Invoice, approve: boolean) {
  if (window.confirm((approve ? 'Confirm bank deposit' : 'Reject claim') + ' · ' + i.Name + ' · ' + i.Amount.toLocaleString() + ' toman?')) {
    return submit({ ID: i.ID, Approve: approve, Reference: refs.value[i.ID] },false)
  }
}
onMounted(() => load(true))
</script>

<style scoped>
.providers { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,255px),1fr)); gap:12px; align-items:start; }
.methods { display:grid; gap:16px; padding:16px; border-radius:20px; background:rgba(var(--v-theme-on-surface),.045); min-width:0; }
.xs-pay { display:grid; gap:20px; padding-block:16px; }
.line { display:flex; flex-wrap:wrap; gap:14px; align-items:center; }
.line .v-input { flex:1 1 152px; min-width:0; }
.invoice { padding:14px; border:1px solid rgba(var(--v-theme-on-surface),.13); border-radius:18px; overflow-wrap:anywhere; }
</style>
