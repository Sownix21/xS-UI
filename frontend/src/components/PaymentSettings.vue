<template>
  <OptionFields>
    <div
      v-if="config"
      class="xs-pay option-form"
    >
      <details class="guide">
        <summary>{{ t('setup') }}</summary>

        <ol>
          <li
            v-for="step in ['step1','step2','step3']"
            :key="step"
          >
            {{ t(step) }}
          </li>
        </ol>
      </details>
      <ManualPayment
        v-if="config.Manual"
        v-model="config.Manual"
        :busy="busy"
        @save="save"
      />
      <section class="option-box checkout">
        <div class="line">
          <v-switch
            v-model="config.CardEnabled"
            :label="t('card')"
            hide-details
          >
            <template #append>
              <HelpTip :text="$t('release.cardHelp')" />
            </template>
          </v-switch>
          <v-switch
            v-model="config.WalletEnabled"
            :label="t('wallet')"
            hide-details
            @update:model-value="v => { if (!v && config) config.Cashback = 0 }"
          >
            <template #append>
              <HelpTip :text="$t('release.walletHelp')" />
            </template>
          </v-switch>
          <v-btn
            color="primary"
            :loading="busy"
            @click="save"
          >
            {{ t('save') }}
          </v-btn>
        </div>
        <div class="line">
          <v-text-field
            v-model.number="config.Minutes"
            type="number"
            :label="t('minutes')"
            hide-details
          />
          <v-text-field
            v-if="config.WalletEnabled"
            v-model.number="config.Cashback"
            type="number"
            :label="t('reward')"
            hide-details
          />
          <v-text-field
            v-if="config.WalletEnabled"
            v-model.number="config.Minimum"
            type="number"
            :label="t('minimum')"
            hide-details
          />
        </div>
        <div
          v-if="config.CardEnabled || config.Cards.length"
          class="line"
        >
          <h3>{{ t('cards') }}</h3>
          <v-btn
            variant="tonal"
            @click="config.Cards.push({ Number: '', Holder: '' })"
          >
            {{ t('addCard') }}
          </v-btn>
        </div>
        <div
          v-for="(card,i) in config.Cards"
          :key="i"
          class="line"
        >
          <v-text-field
            v-model.trim="card.Number"
            :label="t('number')"
            maxlength="16"
            dir="ltr"
            hide-details
          />
          <v-text-field
            v-model.trim="card.Holder"
            :label="t('holder')"
            hide-details
          />
          <v-btn
            icon="mdi-delete-outline"
            :aria-label="t('removeCard')"
            @click="config.Cards.splice(i,1)"
          />
        </div>
        <div
          v-if="config.CardEnabled"
          class="methods"
        >
          <v-switch
            v-model="config.SMSEnabled"
            :label="t('sms')"
            hide-details
          >
            <template #append>
              <HelpTip :text="$t('release.smsHelp')" />
            </template>
          </v-switch>
          <template v-if="config.SMSEnabled">
            <v-switch
              v-model="config.MatchDiscount"
              :label="t('discount')"
              hide-details
            >
              <template #append>
                <HelpTip :text="$t('release.discountHelp')" />
              </template>
            </v-switch>
            <v-text-field
              v-model.trim="config.SMSKey"
              type="password"
              autocomplete="new-password"
              :label="t('token')"
            >
              <template #append>
                <HelpTip :text="$t('release.tokenHelp')" />
              </template>
            </v-text-field>
            <div class="line">
              <v-btn
                variant="tonal"
                @click="generateToken"
              >
                {{ t('generate') }}
              </v-btn>
              <v-btn
                v-if="config.SMSKey && config.SMSKey !== '••••••••'"
                @click="copyValue(config.SMSKey)"
              >
                {{ t('copy') }}
              </v-btn>
            </div>
            <code
              v-if="config.Base"
              dir="ltr"
            >{{ config.Base.replace(/\/+$/, '') }}/pay/deposit</code>
          </template>
          <v-switch
            v-model="config.AIEnabled"
            :label="t('ai')"
            hide-details
          >
            <template #append>
              <HelpTip :text="$t('release.aiHelp')" />
            </template>
          </v-switch>
          <v-text-field
            v-if="config.AIEnabled"
            v-model.trim="config.AIKey"
            autocomplete="new-password"
            type="password"
            :label="t('aiKey')"
          >
            <template #append>
              <HelpTip :text="$t('release.aiKeyHelp')" />
            </template>
          </v-text-field>
        </div>
      </section>
      <section class="option-box checkout">
        <h3>
          <v-icon
            icon="mdi-credit-card-outline"
            size="20"
          /> {{ t('providers') }}
        </h3>
        <v-text-field
          v-model.trim="config.Base"
          :label="t('base')"
          placeholder="https://example.com/sub/"
        >
          <template #append>
            <HelpTip :text="$t('release.baseHelp')" />
          </template>
        </v-text-field>
        <div class="providers">
          <div
            v-for="(label,id) in methods"
            :key="id"
            class="methods"
            :class="{ active: config.Gateways[id].Enabled }"
          >
            <v-switch
              v-model="config.Gateways[id].Enabled"
              :label="label"
              hide-details
              color="primary"
            >
              <template #append>
                <HelpTip :text="gatewayHelp(id)" />
              </template>
            </v-switch>
            <template v-if="config.Gateways[id].Enabled">
              <v-text-field
                v-if="id === 'paystar'"
                v-model.trim="config.Gateways[id].Merchant"
                :label="t('gateway')"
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
                :label="id === 'trx' ? t('tron') : t('ton')"
                dir="ltr"
                hide-details
              />
              <v-text-field
                v-if="rateUnits[id]"
                v-model.number="config.Gateways[id].Rate"
                type="number"
                min="1"
                :label="t('rate', { unit: rateUnits[id] })"
                hide-details
              />
              <template v-if="rateUnits[id]">
                <v-select
                  v-model="config.Gateways[id].RateSource"
                  :items="[{title:op('manual'),value:''},{title:op('automatic'),value:'feed'}]"
                  :label="op('source')"
                />
                <v-text-field
                  v-if="config.Gateways[id].RateSource"
                  v-model.number="config.Gateways[id].Margin"
                  :label="op('margin')"
                  min="0"
                  max="50"
                  type="number"
                />
              </template>
              <small v-if="overview?.Health?.[id]?.Last">
                {{ overview.Health[id].Down?op('hidden'):overview.Health[id].Failures?op('failed'):op('reachable') }} · {{ new Date(overview.Health[id].Last*1000).toLocaleTimeString(numberLocale) }}
              </small>
              <small v-if="overview?.Health?.[id]?.LastSuccess">{{ op('verified') }} · {{ new Date(overview.Health[id].LastSuccess*1000).toLocaleString(numberLocale) }}</small>
              <small v-if="config.Gateways[id].RateSource==='feed'">
                {{ overview?.Health?.[id]?.Rate && Date.now()-overview.Health[id].Quoted*1000 < 1800000 ? op('feed')+' · '+overview.Health[id].Rate : op('fallback') }}
              </small>

              <small v-if="id === 'kartik'">

                <a
                  href="https://kartik.club/docs"
                  target="_blank"
                  rel="noreferrer"
                >Kartik API</a>
              </small>
            </template>
          </div>
        </div>
      </section>
      <v-alert
        v-if="overview?.LedgerError"
        type="warning"
      >
        {{ (salesMessages[locale] ?? salesMessages.en).ledger }}
      </v-alert>
      <PublicSales
        v-if="config.PublicSales"
        v-model="config.PublicSales"
        v-model:web="config.Storefront"
        :inbounds="inboundItems"
        :cards="config.CardEnabled ? config.Cards : []"
        :web-methods="webMethods"
        :stars-enabled="!!config.Gateways.stars?.Enabled"
        :busy="busy"
        @save="save"
      />
      <section class="option-box checkout">
        <div class="line">
          <v-switch
            v-model="config.AutoRenew"
            :disabled="!config.WalletEnabled"
            :label="op('renew')"
          >
            <template #append>
              <HelpTip :text="$t('release.renewHelp')" />
            </template>
          </v-switch>
        </div>
        <template v-if="launchLinks.length">
          <div
            v-for="link in launchLinks"
            :key="link.label"
            class="launch-link"
          >
            <div>
              <strong>{{ link.label }}</strong>
              <code dir="ltr">{{ link.url }}</code>
            </div>
            <v-btn
              size="small"
              variant="tonal"
              @click="copyValue(link.url)"
            >
              {{ t('copy') }}
            </v-btn>
          </div>
          <small v-if="config.PublicSales?.MiniApp">{{ t('miniRoute') }}</small>
        </template>
        <v-alert v-if="overview?.Paused">
          {{ op('paused') }}
        </v-alert>
        <div class="line">
          <h3 id="offers">
            {{ t('offers') }}
            <HelpTip :text="$t('release.payHint')" />
          </h3>
          <v-btn
            variant="tonal"
            @click="config.Offers.push({ Title: '', Amount: 0, Days: 0, GiB: 0, TopUp: false, InboundIDs: '', Renew: false })"
          >
            {{ t('addOffer') }}
          </v-btn>
        </div>
        <div
          v-for="(o,i) in config.Offers"
          :key="i"
          class="line offer"
        >
          <v-text-field
            v-model.trim="o.Title"
            :label="t('title')"
            hide-details
          />
          <v-text-field
            v-model.number="o.Amount"
            type="number"
            :label="t('price')"
            hide-details
          />
          <v-switch
            v-model="o.TopUp"
            :label="t('deposit')"
            hide-details
            @update:model-value="v => { if (v) { o.Days = o.GiB = 0; o.Renew = false; o.Policy = null; o.InboundIDs = '' } }"
          >
            <template #append>
              <HelpTip :text="$t('release.depositHelp')" />
            </template>
          </v-switch>
          <template v-if="!o.TopUp">
            <v-select
              :model-value="o.Renew ? 'Renew' : o.InboundIDs ? 'New' : 'Add-on'"
              :label="t('fulfil')"
              :items="[{title:t('addon'),value:'Add-on'},{title:t('renew'),value:'Renew'},{title:t('new'),value:'New'}]"
              :hint="config.Storefront ? (o.InboundIDs ? t('publicShop') : t('existingOnly')) : ''"
              persistent-hint
              hide-details="auto"
              @update:model-value="v => { o.Renew = v === 'Renew'; o.InboundIDs = v === 'New' ? ' ' : ''; if(v === 'Add-on') o.Policy = null; if(o.Renew && o.Policy) o.Policy.FirstUse = false }"
            >
              <template #append>
                <HelpTip :text="$t('release.fulfilHelp')" />
              </template>
            </v-select>
            <v-select
              v-if="o.InboundIDs"
              :model-value="o.InboundIDs.split(',').map(Number).filter(Boolean)"
              :items="inboundItems"
              :label="t('inbounds')"
              multiple
              chips
              hide-details
              @update:model-value="ids => o.InboundIDs = ids.join(',') || ' '"
            />
            <v-text-field
              v-model.number="o.Days"
              type="number"
              :label="o.Renew || o.InboundIDs ? t('days') : t('extra')"
              hide-details
            />
            <v-text-field
              v-model.number="o.GiB"
              type="number"
              min="0"
              max="100000"
              :label="o.Renew || o.InboundIDs ? t('quota') : t('gib')"
              hide-details
            />
          </template>
          <details
            v-if="!o.TopUp&&(o.InboundIDs||o.Renew)"
            style="flex-basis:100%"
          >
            <summary>{{ op('plan') }}</summary>
            <v-switch
              :model-value="!!o.Policy"
              :label="op('apply')"
              @update:model-value="v=>o.Policy=v?defaults():null"
            >
              <template #append>
                <HelpTip :text="$t('release.policyHelp')" />
              </template>
            </v-switch>
            <div
              v-if="o.Policy"
              class="line"
            >
              <v-text-field
                v-for="k in planFields"
                :key="k"
                v-model.number="o.Policy[k]"
                :label="op(k)"
                :disabled="k==='ResetDays' && o.Policy.FirstUse"
                type="number"
                min="0"
              >
                <template #append>
                  <HelpTip :text="$t('release.'+limitHelp[k])" />
                </template>
              </v-text-field>
              <v-switch
                v-if="o.Policy.DeviceLimit"
                v-model="o.Policy.DeviceStrict"
                :label="op('strict')"
              >
                <template #append>
                  <HelpTip :text="$t('release.hwidHint')" />
                </template>
              </v-switch>
              <v-switch
                v-if="!o.Renew&&!o.Policy.ResetDays"
                v-model="o.Policy.FirstUse"
                :label="op('firstUse')"
              >
                <template #append>
                  <HelpTip :text="$t('release.firstHelp')" />
                </template>
              </v-switch>
            </div>
          </details>
          <v-switch
            v-if="o.InboundIDs"
            v-model="o.HoldDelivery"
            :label="cm('hold')"
            hide-details
          >
            <template #append>
              <HelpTip :text="cm('holdHelp')" />
            </template>
          </v-switch>
          <v-select
            v-model="o.Channels"
            class="channel-picker"
            :items="items(channels)"
            :label="cm('channels')"
            multiple
            chips
            hide-details
          >
            <template #append>
              <HelpTip :text="cm('planHelp')" />
            </template>
          </v-select>
          <v-select
            v-model="o.Allowed"
            class="method-picker"
            :items="[...items(['manual','card','wallet']),...Object.entries(methods).map(([value,title])=>({value,title}))]"
            :label="cm('allowed')"
            multiple
            chips
            hide-details
          >
            <template #append>
              <HelpTip :text="cm('planHelp')" />
            </template>
          </v-select>
          <v-text-field
            v-if="config.Manual?.Enabled && !o.TopUp"
            v-model.number="o.ManualPrice"
            type="number"
            :label="cm('manual')+' · '+config.Manual.Currency"
            min="0"
            hide-details
          >
            <template #append>
              <HelpTip :text="cm('planHelp')" />
            </template>
          </v-text-field>
          <v-btn
            icon="mdi-delete-outline"
            :aria-label="t('removeOffer')"
            @click="config.Offers.splice(i,1)"
          />
        </div>
        <v-btn
          :loading="busy"
          color="primary"
          @click="save"
        >
          {{ t('save') }}
        </v-btn>
      </section>
      <section class="option-box checkout">
        <div class="line">
          <h3 id="invoices">
            {{ t('invoices') }} <HelpTip :text="cm('reviewHelp')" />
          </h3>
          <v-btn
            :loading="busy"
            variant="tonal"
            @click="load(false)"
          >
            {{ t('refresh') }}
          </v-btn>
        </div>
        <details>
          <summary>{{ op('bank') }} · {{ overview?.Deposits?.length||0 }}</summary>
          <v-text-field
            v-model="search"
            :label="op('search')"
          />
          <p
            v-for="d in overview?.Deposits?.filter(d=>[d.Amount,d.Result,d.Invoice].join(' ').includes(search))"
            :key="d.ID"
          >
            {{ new Date(d.Created*1000).toLocaleString() }} · {{ d.Amount }} · {{ depositResult(d.Result) }} {{ d.Invoice }}
            <v-btn
              v-if="d.Result==='unmatched'"
              size="small"
              @click="attachDeposit(d.ID)"
            >
              {{ op('link') }}
            </v-btn>
          </p>
        </details>
        <details>
          <summary>{{ op('refunds') }}</summary><p
            v-for="r in overview?.Refunds"
            :key="r.ID"
          >
            {{ r.Invoice }} · {{ r.Mode }} · {{ r.Amount }} · {{ r.Reason }} · {{ r.Actor }}
          </p>
        </details>
        <TelegramOrders
          v-if="overview?.BotOrders && Object.keys(overview.BotOrders).length"
          :ledger="overview.BotOrders"
          @refresh="load(false)"
        />
        <p v-if="!invoices.length && !Object.keys(overview?.BotOrders??{}).length">
          {{ t('empty') }}
        </p>
        <div
          v-for="inv in invoices"
          :key="inv.ID"
          class="line invoice"
        >
          <span><b>{{ inv.Name }} · {{ inv.Title }}</b><br><small style="overflow-wrap:anywhere;user-select:all">{{ inv.ID }}</small><br>{{ new Date(inv.CreatedAt*1000).toLocaleString(numberLocale) }}</span>
          <span>{{ (inv.Method === 'kartik' && inv.Units ? inv.Units : inv.Amount).toLocaleString(numberLocale) }} {{ inv.Currency || t('toman') }} · {{ inv.Method==='manual'?cm('manual'):methods[inv.Method] || t(inv.Method) }} {{ inv.Card.slice(-4) }}</span>
          <v-chip>{{ inv.State==='cancelled'?$t('actions.cancel'):t(inv.State === 'open' && inv.Expires*1000 <= Date.now() ? 'expired' : inv.State) }}</v-chip>
          <v-btn
            v-if="inv.Similar"
            color="warning"
            @click="viewReceipt(inv.ID,inv.Similar)"
          >
            {{ op('similar') }}
          </v-btn>
          <v-btn
            v-if="inv.State==='paid' && inv.HoldDelivery && !inv.RefundPending"
            @click="release(inv.ID)"
          >
            {{ cm('release') }}
          </v-btn>
          <span v-if="inv.ReleasedBy">{{ cm('release') }} · {{ inv.ReleasedBy }}</span>
          <v-btn
            v-if="(inv.State==='paid'||inv.Sync)&&!inv.HoldDelivery&&!inv.RefundPending"
            @click="retry(inv.ID)"
          >
            {{ op('retry') }} · {{ inv.Failures }}
          </v-btn>
          <v-btn
            v-if="!inv.RefundPending&&['paid','delivered'].includes(inv.State)&&!inv.Sync&&inv.Method!=='refund'&&inv.Amount>inv.Refunded"
            @click="refund(inv)"
          >
            {{ op('refund') }} · {{ inv.Amount-inv.Refunded }}
          </v-btn>
          <v-btn
            v-if="inv.RefundPending"
            color="warning"
            @click="resolveStars(inv)"
          >
            {{ op('resolve') }}
          </v-btn>
          <span v-if="inv.State==='paid'&&inv.FailureCode">{{ op(inv.FailureCode) }} · {{ op('next') }} {{ new Date(inv.NextRetry*1000).toLocaleString(numberLocale) }}</span>
          <v-btn
            v-if="inv.State==='open'&&inv.ProviderRef"
            @click="retry(inv.ID)"
          >
            {{ op('recheck') }}
          </v-btn>
          <span v-if="inv.SMSMatch">{{ t('match') }}</span>
          <span v-if="inv.Hint">{{ t(inv.Hint === 'OCR unavailable' ? 'ocrError' : inv.Hint.startsWith('OCR fields match') ? 'ocrMatch' : 'ocrMismatch') }}</span>
          <v-btn
            v-if="inv.HasReceipt"
            variant="tonal"
            @click="viewReceipt(inv.ID)"
          >
            {{ t('receipt') }}
          </v-btn>
          <details>
            <summary>{{ cm('activity') }} · {{ cm(inv.Origin || (inv.Method==='stars'?'Telegram':'dashboard')) }} {{ inv.TelegramID||'' }}</summary>
            <p v-if="inv.Submitted">
              {{ t('receipt') }} · {{ new Date(inv.Submitted*1000).toLocaleString(numberLocale) }}
            </p>
            <p v-if="inv.Closed">
              {{ new Date(inv.Closed*1000).toLocaleString(numberLocale) }} · {{ inv.Reviewer }}
            </p>
            <p v-if="inv.NextExpiry!==inv.PreviousExpiry">
              {{ inv.PreviousExpiry?new Date(inv.PreviousExpiry*1000).toLocaleDateString(numberLocale):'∞' }} → {{ new Date(inv.NextExpiry*1000).toLocaleDateString(numberLocale) }}
            </p>
            <p v-if="inv.PreviousVolume!==inv.NextVolume">
              {{ inv.PreviousVolume/2**30 || '∞' }} → {{ inv.NextVolume/2**30 || '∞' }} GiB
            </p>
            <p v-if="inv.WalletDelta">
              {{ cm('wallet') }} · {{ inv.WalletDelta }}
            </p>
            <p v-if="inv.NoticeAttempts">
              {{ cm('failed') }} · {{ inv.NoticeAttempts }}
            </p>
          </details>
          <span v-if="inv.Claim">{{ t('claim') }} {{ inv.Claim }}</span>
          <template v-if="inv.State === 'review'">
            <v-text-field
              v-if="inv.Method!=='manual'||!inv.Claim"
              v-model.trim="refs[inv.ID]"
              :label="t('bankRef')"
              hide-details
            />
            <v-btn
              :disabled="busy || (inv.Method==='card' && !refs[inv.ID])"
              color="primary"
              @click="review(inv,true)"
            >
              {{ t('approve') }}
            </v-btn>
            <v-btn
              :disabled="busy"
              color="error"
              variant="text"
              @click="review(inv,false)"
            >
              {{ t('reject') }}
            </v-btn>
          </template>
          <span v-else-if="inv.Reviewer">{{ inv.Reviewer }} {{ inv.BankRef }}</span>
        </div>
      </section>
      <v-dialog
        :model-value="!!receipt"
        :max-width="priorReceipt?1000:550"
        @update:model-value="closeReceipt"
      >
        <v-card>
          <v-card-actions>
            <v-btn @click="closeReceipt">
              {{ t('close') }}
            </v-btn>
          </v-card-actions>
          <div style="display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:12px;padding:12px">
            <div>
              <b>{{ t('receipt') }}</b><img
                :src="receipt"
                :alt="t('bank')"
                style="width:100%"
              >
            </div>
            <div v-if="priorReceipt">
              <b>{{ op('earlier') }}</b><img
                :src="priorReceipt"
                :alt="op('earlier')"
                style="width:100%"
              >
            </div>
          </div>
        </v-card>
      </v-dialog>
    </div>
  </OptionFields>
</template>

<script lang="ts" setup>
import { i18n } from '@/locales'
const op=(key:string)=>i18n.global.t('ops.'+key)
import HttpUtils from '@/plugins/httputil'
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import Data from '@/store/modules/data'
import { push } from 'notivue'
import { useI18n } from 'vue-i18n'
import TelegramOrders from './TelegramOrders.vue'
import ManualPayment from './ManualPayment.vue'
import {cm,channels,items,instructionLanguages,type ManualSettings} from '@/locales/commerce'
import PublicSales from './PublicSales.vue'
import { salesMessages } from '@/locales/publicSales'
import { validSales, type Sales, type SalesOrder } from '@/types/publicSales'
import { payMessages } from '@/locales/pay'

const { t, locale } = useI18n({ useScope:'local', messages: payMessages })
const numberLocale = computed(() => locale.value.replace(/^zh(Han[st])$/, 'zh-$1'))
function depositResult(value:string) {
  const keys: Record<string,string> = { 'amount match':'smsAmount', 'linked for review':'smsManual', unmatched:'smsNone' }
  return keys[value] ? op(keys[value]) : value
}
function generateToken() {
  if (config.value) config.value.SMSKey = Array.from(crypto.getRandomValues(new Uint8Array(32)), n => n.toString(16).padStart(2,'0')).join('')
}
const launchLinks = computed(() => {
  try {
    const base = new URL(config.value?.Base || '')
    if (base.protocol !== 'https:' || base.username || base.password || base.search || base.hash) return []
    const shop = base.href.replace(/\/$/, '') + '/store/'
    const c=config.value
    if(!c?.PublicSales?.Enabled)return []
    const links=[]
    if(c.Storefront)links.push({label:t('publicShop'),url:shop})
    if(c.PublicSales.MiniApp)links.push(
      { label: 'Telegram Mini App · BotFather', url: base.origin + '/m/' },
      { label: t('fullMini'), url: shop + 'mini' },
    )
    return links
  } catch { return [] }
})
async function copyValue(value: string) {
  try {
    await navigator.clipboard.writeText(value)
    push.success({ message: t('copied') })
  } catch { push.error({ message: t('check') }) }
}

const inboundItems = computed(() => Data().inbounds
  .filter(i => i.enable && ['mixed','socks','http','naive','shadowsocks','shadowtls','vmess','vless','anytls','trojan','hysteria','hysteria2','snell','tuic','ssh','mtproxy'].includes(i.type))
  .map(i => ({ title: i.tag, value: i.id })))
const methods: Record<string,string> = {
  kartik:'Kartik · کارتیک',
  zarinpal:'Zarinpal', zibal:'Zibal', nextpay:'NextPay', aqaye:'Aqaye Pardakht', vandar:'Vandar', paystar:'PayStar', bitpay:'BitPay.ir',
  trx:'TRON · TRX', ton:'TON', nowpayments:'NOWPayments', plisio:'Plisio', stars:'Telegram Stars',
}
const webMethods=computed(()=>[
  ...(config.value?.Manual?.Enabled?[{title:cm("manual"),value:"manual"}]:[]),
  ...(config.value?.CardEnabled?[{title:t('card'),value:'card'}]:[]),
  ...Object.entries(methods).filter(([id])=>id!=='stars' && config.value?.Gateways[id]?.Enabled)
    .map(([value,title])=>({title,value})),
])
const rateUnits: Record<string,string> = { trx:'TRX', ton:'TON', nowpayments:'USD', plisio:'USD', stars:'XTR' }
function gatewayHelp(id:string) {
  const hint = (key:string) => i18n.global.t('release.' + key)
  if (id === 'stars') return hint('starsHelp')
  const setup: Record<string,string> = {
    kartik: 'kartikHelp', paystar: 'paystarHelp', trx: 'chainHelp', ton: 'chainHelp',
    nowpayments: 'cryptoHelp', plisio: 'cryptoHelp',
  }
  return hint(setup[id] ?? 'merchantHelp') + ' ' + hint('gatewayHelp')
}
function keyLabel(id:string) {
  if (id === 'zarinpal' || id === 'zibal') return t('merchant')
  if (id === 'aqaye') return 'PIN'
  if (id === 'paystar') return t('signature')
  return (id === 'trx' ? 'TRONSCAN ' : id === 'ton' ? 'TON Center ' : '') + t('apiKey')
}
const receipt = ref(''),priorReceipt=ref('')
function closeReceipt() {
  if (receipt.value) URL.revokeObjectURL(receipt.value)
  receipt.value = ''
  if(priorReceipt.value)URL.revokeObjectURL(priorReceipt.value)
  priorReceipt.value=''
}
onBeforeUnmount(closeReceipt)
async function viewReceipt(id:string,prior?:string) {
  if(!await operation("verify"))return
  const r = await fetch('api/payments?receipt='+encodeURIComponent(id), {headers:{'X-Requested-With':'XMLHttpRequest'}})
  if (r.ok && r.headers.get('Content-Type')?.startsWith('image/jpeg')) {
    closeReceipt()
    receipt.value = URL.createObjectURL(await r.blob())
    if(prior){
      const other=await fetch('api/payments?receipt='+encodeURIComponent(prior),{headers:{'X-Requested-With':'XMLHttpRequest'}})
      if(other.ok&&other.headers.get('Content-Type')?.startsWith('image/jpeg'))priorReceipt.value=URL.createObjectURL(await other.blob())
    }
  }
}
import {operation} from '@/plugins/operations'
const limitHelp = {
  IPLimit: 'ipLimitHelp', ConnectionLimit: 'connectionLimitHelp', DeviceLimit: 'deviceLimitHelp',
  UploadMbps: 'uploadMbpsHelp', DownloadMbps: 'downloadMbpsHelp', ResetDays: 'resetDaysHelp',
} as const
const planFields=['IPLimit','ConnectionLimit','DeviceLimit','UploadMbps','DownloadMbps','ResetDays'] as const
const defaults=()=>({IPLimit:0,ConnectionLimit:0,DeviceLimit:0,UploadMbps:0,DownloadMbps:0,DeviceStrict:false,ResetDays:0,FirstUse:false})
interface Config {
  Manual?:ManualSettings
  PublicSales?:Sales|null
  Storefront:boolean
  AutoRenew:boolean
  Gateways: Record<string,{ Enabled:boolean, Margin?:number,RateSource?:string, Key:string, Merchant:string, Rate:number, Address:string }>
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
  Offers: { HoldDelivery?:boolean, Channels?:string[], Allowed?:string[], ManualPrice?:number, Policy?: ReturnType<typeof defaults>|null, Title: string, Amount: number, Days: number, GiB: number, TopUp: boolean, Renew: boolean, InboundIDs: string }[]
}
interface Invoice {
  Similar:string
  RefundPending:string
  Refunded:number
  Sync:boolean
  Failures:number
  NextRetry:number
  FailureCode:string
  ProviderRef:string
  Hint:string
  HasReceipt:boolean
  SMSMatch:boolean
  ID: string
  Name: string
  Title: string
  Amount: number
  Units: number
  CreatedAt: number
  Expires: number
  ReleasedBy:string, HoldDelivery:boolean, Origin:string, Currency:string, NoticeAttempts:number, TelegramID:number, PreviousExpiry:number, NextExpiry:number, PreviousVolume:number, NextVolume:number, Closed:number, Submitted:number, WalletDelta:number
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
interface Overview {BotOrders?:Record<string,SalesOrder>,LedgerError?:boolean,Config:Config,Revision:string,Invoices:Invoice[],Paused:boolean,Health:Record<string,{Failures:number,LastSuccess:number,Down:boolean,Rate:number,Last:number,Quoted:number}>,Deposits:{ID:number,Amount:number,Result:string,Invoice:string,Created:number}[],Refunds:{ID:string,Invoice:string,Mode:string,Amount:number,Reason:string,Actor:string}[]}
const overview=ref<Overview>(),search=ref('')
async function attachDeposit(Device:number){
 const ID=prompt(op('match'))
 if(ID){await operation('deposit',{Device,ID:ID.trim()});await load(false)}
}
async function release(ID:string){
 if(confirm(cm('release')+' · '+ID+'?')){await operation('releaseInvoice',{ID});await load(false)}
}
async function retry(ID:string){await operation('retry',{ID});await load(false)}
async function resolveStars(inv:Invoice){
 const Mode=prompt(op('check'))
 if(Mode!=='confirmed'&&Mode!=='refused')return
 const Reference=prompt(op('reference'))
 if(!Reference)return
 await operation('resolveStars',{ID:inv.ID,Request:inv.RefundPending,Mode,Reference})
 await load(false)
}
async function refund(inv:Invoice){
 const Amount=Number(prompt(op('amount'),String(inv.Amount-inv.Refunded)))
 if(!Amount)return
 const Mode=prompt(op('modes')+(inv.Method==='stars'?' · '+op('stars'):''),inv.Method==='stars'?'stars':inv.Currency&&inv.Currency!=='TOMAN'?'external':'wallet')
 if(!Mode)return
 const Reference=Mode==='external'?prompt(op('payout')):''
 const Reason=prompt(op('reason'))
 if(!Reason||!confirm(Mode+' · '+Amount+' · '+inv.Name+'? '+op('access')))return
 await operation('refund',{ID:inv.ID,Request:crypto.randomUUID(),Amount,Mode,Reason,Reference})
 await load(false)
}
async function load(settings: boolean) {
  const { success, obj } = await HttpUtils.get<Overview>('api/payments')
  if (!success || !obj) return
  if (settings) {
    const manual = obj.Config.Manual
    if (manual) {
      manual.Instructions ??= {}
      manual.InstructionLanguage ||= instructionLanguages.find(lang => manual.Instructions[lang]?.trim()) ?? 'en'
    }
    obj.Config.Gateways ??= {}
    for (const id of Object.keys(methods)) {
      obj.Config.Gateways[id] ??= { Enabled:false, Key:'', Merchant:'', Rate:0, Address:'' }
      obj.Config.Gateways[id].RateSource ??= ''
      obj.Config.Gateways[id].Margin ??= 0
    }
    config.value = obj.Config
    revision = obj.Revision
  }
  overview.value=obj
  invoices.value = obj.Invoices
}
async function submit(body: object, settings: boolean) {
  busy.value = true
  try {
    const result = await HttpUtils.post('api/payments', body, { headers: { 'Content-Type': 'application/json' } })
    if (result.success) {
      push.success({ message: settings ? t('saved') : t('updated') })
      await load(settings)
    }
  } finally { busy.value = false }
}
function save() {
  const c = config.value
  if (!c || (c.PublicSales && !validSales(c.PublicSales)) ||
    (c.PublicSales?.Enabled && (c.Storefront || c.PublicSales.MiniApp) && !c.Base) || c.Minutes < 5 || c.Minutes > 1440 ||
    (c.CardEnabled && (!c.Cards.length || c.Cards.some(card => !/^\d{16}$/.test(card.Number) || !card.Holder))) ||
    c.Offers.some(o => {
      if (!o.Title || !o.Amount) return true
      if (o.TopUp) return !c.WalletEnabled
      if (o.Renew || o.InboundIDs) {
        return o.InboundIDs === ' ' || !Number.isInteger(o.Days) || o.Days <= 0 ||
          !Number.isInteger(o.GiB) || o.GiB < 0 || o.GiB > 100000
      }
      return !o.Days && !o.GiB
    })) {
    push.error({message:t('check')})
    return
  }
  if(c.PublicSales){
    for(const plan of [...Object.values(c.PublicSales.Bot.plans), c.PublicSales.Bot.custom]){
      if(plan && !plan.deviceLimit)plan.deviceStrict=false
    }
  }
  if (!c.WalletEnabled) c.AutoRenew = false
  for (const offer of c.Offers) {
    if (!offer.InboundIDs) delete offer.HoldDelivery
    if (!offer.ManualPrice || offer.TopUp) delete offer.ManualPrice
    if (!offer.Renew && !offer.InboundIDs) offer.Policy = null
    if (offer.Policy && !offer.Policy.DeviceLimit) offer.Policy.DeviceStrict = false
  }
  if (config.value && !config.value.CardEnabled) {
    config.value.AIEnabled = false
    config.value.SMSEnabled = false
  }
  return submit({ Config: config.value, Revision: revision },true) }
function review(i: Invoice, approve: boolean) {
  if (window.confirm((approve ? t('confirm') : t('deny')) + ' · ' + i.Name + ' · ' + i.Amount.toLocaleString() + ' ' + (i.Currency||t('toman')) + '?')) {
    return submit({ ID: i.ID, Approve: approve, Reference: refs.value[i.ID] },false)
  }
}
import router from '@/router'
import {watch,nextTick} from 'vue'
async function focusSection(){
 const section=router.currentRoute.value.query.section
 await nextTick()
 if(section==='offers'||section==='invoices')document.getElementById(section)?.scrollIntoView({block:'center'})
}
watch(()=>router.currentRoute.value.query.section,focusSection)
let refreshTimer: ReturnType<typeof setInterval>
onMounted(async()=>{
 refreshTimer=setInterval(()=>{if(!document.hidden&&!busy.value&&overview.value)void load(false)},15000)
 await load(true);await focusSection()
})
onBeforeUnmount(()=>clearInterval(refreshTimer))
</script>

<style scoped>
.guide { background:rgba(var(--v-theme-primary),.08); border-radius:20px; padding:16px 20px; }
.guide summary { font-weight:650; cursor:pointer; }
.guide ol { padding-inline-start:1.4rem; margin-top:10px; }
.guide li + li { margin-block-start:6px; }
.xs-pay > *, .methods > * { min-inline-size:0; overflow-wrap:anywhere; }
.xs-pay :deep(.v-btn:not(.v-btn--icon)) { white-space: normal; height:auto; min-height:40px; padding-block:8px; }
.xs-pay :deep(.v-btn__content) { white-space: inherit; }

.providers { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,255px),1fr)); gap:12px; align-items:start; }
.methods,.offer { padding:12px; border-radius:16px; background:rgba(var(--v-theme-on-surface),.045); border:1px solid var(--edge); min-width:0; }
.methods { display:grid; grid-template-columns:minmax(0,1fr); gap:12px; }
.providers .methods { padding:6px 10px; }
.providers .active { padding-bottom:14px; border-color:rgba(var(--v-theme-primary),.4); background:rgba(var(--v-theme-primary),.065); }
.launch-link { display:flex; align-items:center; justify-content:space-between; gap:12px; flex-wrap:wrap; padding:10px 14px; border-radius:16px; background:rgba(var(--v-theme-on-surface),.055); }
.launch-link > div { min-width:0; flex:1 1 190px; font-size:.85rem; }
.launch-link code { display:block; overflow-wrap:anywhere; user-select:all; margin-top:4px; }
.checkout { display:grid; grid-template-columns:minmax(0,1fr); gap:14px; }
.checkout > .v-btn { justify-self:start; }
.checkout h3 { font-size:1rem; }
.checkout summary { cursor:pointer; padding-block:6px; font-weight:600; }
/* Let the help icon and the selected chips wrap as one field. */
.xs-pay .offer > .v-input { flex:1 0 min(100%,max(12rem, 30%)); max-width:100%; }
.xs-pay .offer > .channel-picker { flex-basis:min(100%,17rem); }
.xs-pay .offer > .method-picker { flex-basis:min(100%,17rem); }
.offer :deep(.v-field-label) { overflow-wrap:normal; white-space:nowrap; }
.offer :deep(.v-select__selection) { max-width:100%; }
.xs-pay .v-switch { min-width:min(100%,190px); }
.xs-pay .methods .v-switch { min-width:0; }
.xs-pay .line > span { min-width:0; overflow-wrap:anywhere; }
@media (max-width:600px) {
  .checkout { padding:12px; }
  .checkout .line > .v-input, .xs-pay .checkout .offer > .v-input { flex-basis:100%; }
}
.xs-pay { display:grid; grid-template-columns:minmax(0,1fr); gap:14px; padding-block:16px; }
.line { display:flex; flex-wrap:wrap; gap:14px; align-items:center; }
.line .v-input { flex:1 1 152px; min-width:0; }
.invoice { padding:14px; border:1px solid rgba(var(--v-theme-on-surface),.13); border-radius:18px; overflow-wrap:anywhere; }
</style>
