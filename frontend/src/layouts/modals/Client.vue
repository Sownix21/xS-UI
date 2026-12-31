<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="800"
  >
    <v-card
      class="rounded-lg"
      :loading="loading"
    >
      <v-card-title>
        {{ $t('actions.' + title) + " " + $t('objects.client') }}
      </v-card-title>
      <v-divider />
      <v-skeleton-loader
        v-if="loading"
        class="mx-auto border"
        width="95%"
        type="card, text, divider, list-item-two-line"
      />
      <v-card-text class="client-editor-body">
        <v-container
          style="padding: 0;"
          :hidden="loading"
        >
          <v-tabs
            v-model="tab"
            align-tabs="center"
          >
            <v-tab value="t1">
              {{ $t('client.basics') }}
            </v-tab>
            <v-tab value="t2">
              {{ $t('client.config') }}
            </v-tab>
            <v-tab value="t3">
              {{ $t('client.links') }}
            </v-tab>
            <v-tab
              v-if="id"
              value="commerce"
            >
              Telegram · xS-Pay
            </v-tab>
          </v-tabs>
          <v-window
            v-model="tab"
            class="client-editor-tabs"
          >
            <v-window-item value="t1">
              <v-select
                v-if="!id && plans.length"
                :label="$t('ops.applyPlan')"
                :items="plans"
                item-title="Title"
                return-object
                @update:model-value="applyPlan"
              />

              <div class="client-form-row">
                <div>
                  <v-switch
                    v-model="client.enable"
                    color="primary"
                    :label="$t('enable')"
                    hide-details
                  />
                </div>
                <div>
                  <v-combobox
                    v-model="client.group"
                    :items="groups"
                    :label="$t('client.group')"
                    hide-details
                  />
                </div>
              </div>
              <div class="client-form-row">
                <div>
                  <v-text-field
                    v-model="client.name"
                    :label="$t('client.name')"
                    hide-details
                  />
                </div>
                <div>
                  <v-text-field
                    v-model="client.desc"
                    :label="$t('client.desc')"
                    hide-details
                  />
                </div>
                <div>
                  <v-text-field
                    v-model="client.remark"
                    :label="$t('client.remark')"
                    hide-details
                  />
                </div>
              </div>
              <div class="client-form-row">
                <div>
                  <v-text-field
                    v-model.number="Volume"
                    type="number"
                    min="0"
                    :label="$t('stats.volume')"
                    suffix="GiB"
                    hide-details
                  />
                </div>
                <div
                  v-if="!(client.delayStart && !client.autoReset)"
                >
                  <DatePick
                    :expiry="expDate"
                    @submit="setDate"
                  />
                </div>
                <div
                  v-if="(client.autoReset || client.delayStart) && !(client.autoReset && client.resetMonthDay)"
                >
                  <v-text-field
                    v-model.number="resetDays"
                    type="number"
                    min="1"
                    :label="$t('client.resetDays')"
                    hide-details
                  />
                </div>
                <v-select
                  v-if="client.autoReset"
                  :model-value="!!client.resetMonthDay"
                  :label="$t('client.resetCycle')"
                  :items="[{title: $t('client.resetDays'), value: false}, {title: $t('client.calendarMonth'), value: true}]"
                  hide-details
                  @update:model-value="client.resetMonthDay = $event ? 1 : 0; client.nextReset = 0"
                />
                <v-select
                  v-if="client.autoReset && client.resetMonthDay"
                  v-model="client.resetMonthDay"
                  :items="billingDays"
                  hide-details
                  :label="$t('client.billingDay')"
                />
              </div>
              <div class="client-form-row">
                <div>
                  <v-text-field
                    v-model.number="client.ipLimit"
                    :label="$t('client.ipLimit')"
                    :rules="[validLimit]"
                    type="number"
                    min="0"
                    step="1"
                  >
                    <template #append>
                      <HelpTip :text="$t('release.ipLimitHelp')" />
                    </template>
                  </v-text-field>
                </div>
                <div>
                  <v-text-field
                    v-model.number="client.connectionLimit"
                    :label="$t('client.connectionLimit')"
                    :rules="[validLimit]"
                    type="number"
                    min="0"
                    step="1"
                  >
                    <template #append>
                      <HelpTip :text="$t('release.connectionLimitHelp')" />
                    </template>
                  </v-text-field>
                </div>
              </div>
              <div class="client-form-row">
                <div
                  v-for="field in (['deviceLimit','uploadMbps','downloadMbps'] as const)"
                  :key="field"
                >
                  <v-text-field
                    v-model.number="client[field]"
                    :label="$t('client.'+field)"
                    :rules="[validLimit]"
                    type="number"
                    min="0"
                    step="1"
                    placeholder="0"
                  >
                    <template #append>
                      <HelpTip :text="$t('release.'+field+'Help')" />
                    </template>
                  </v-text-field>
                </div>
                <v-switch
                  v-if="client.deviceLimit"
                  v-model="client.deviceStrict"
                  :label="$t('ops.strictDevice')"
                >
                  <template #append>
                    <HelpTip :text="$t('release.hwidHint')" />
                  </template>
                </v-switch>
              </div>

              <FormatMask
                v-model="client.disabledFormats"
                class="my-4"
              />
              <div class="client-form-row">
                <div>
                  <v-switch
                    v-model="delayStart"
                    color="primary"
                    :disabled="client.up+client.down>0"
                    :label="$t('client.delayStart')"
                    hide-details
                  />
                </div>
                <div>
                  <v-switch
                    v-model="autoReset"
                    color="primary"
                    :label="$t('client.autoReset')"
                    hide-details
                  />
                </div>
              </div>
              <div
                v-if="id > 0"
                class="client-form-row"
              >
                <div
                  class="d-flex flex-column"
                >
                  <div class="d-flex justify-space-between align-center">
                    <div>
                      {{ $t('stats.usage') }}: {{ total }}<sup
                        v-if="percent>0"
                        dir="ltr"
                      >({{ percent }}%)</sup>
                    </div>
                    <v-btn
                      :aria-label="$t('reset')"
                      density="compact"
                      variant="text"
                      icon="mdi-restore"
                      @click="resetUsage"
                    >
                      <v-tooltip
                        activator="parent"
                        location="top"
                      >
                        {{ $t('reset') }}
                      </v-tooltip>
                      <v-icon />
                    </v-btn>
                  </div>
                  <v-progress-linear
                    v-if="client.volume>0"
                    v-model="percent"
                    :color="percentColor"
                    bottom
                  />
                </div>
                <div>
                  <v-icon
                    icon="mdi-upload"
                    color="warning"
                  /><span class="text-warning">{{ up }}</span>
                  /
                  <v-icon
                    icon="mdi-download"
                    color="success"
                  /><span class="text-success">{{ down }}</span>
                </div>
              </div>
              <div
                v-if="id >0 && client.autoReset"
                class="client-form-row"
              >
                <div>
                  <div class="text-medium-emphasis">
                    {{ $t('client.nextReset') }}
                  </div>
                  <div dir="ltr">
                    {{ nextResetFormatted }}
                  </div>
                </div>
                <div>
                  <div class="text-medium-emphasis">
                    {{ $t('main.stats.totalUsage') }}
                  </div>
                  <div>
                    <v-icon
                      icon="mdi-upload"
                      color="warning"
                    /><span class="text-warning">{{ totalUp }}</span>
                    /
                    <v-icon
                      icon="mdi-download"
                      color="success"
                    /><span class="text-success">{{ totalDown }}</span>
                  </div>
                </div>
              </div>
              <div class="client-form-row">
                <div>
                  <v-select
                    v-model="clientInbounds"
                    :items="inboundTags"
                    :label="$t('client.inboundTags')"
                    clearable
                    multiple
                    chips
                    hide-details
                  >
                    <template #append>
                      <v-icon
                        v-tooltip:top="$t('all')"
                        :aria-label="$t('all')"
                        icon="mdi-set-all"
                        @click="setAllInbounds"
                      />
                    </template>
                  </v-select>
                </div>
              </div>
            </v-window-item>
            <v-window-item value="t2">
              <v-row>
                <v-col
                  cols="12"
                  sm="6"
                  md="4"
                >
                  <v-btn
                    variant="tonal"
                    @click="shuffle()"
                  >
                    {{ $t('reset') + ' - ' + $t('all') }}<v-icon icon="mdi-refresh" />
                  </v-btn>
                </v-col>
              </v-row>
              <v-row
                v-for="key in Object.keys(clientConfig)"
                :key="key"
              >
                <v-col
                  cols="12"
                  md="3"
                  align="end"
                  align-self="center"
                >
                  {{ key }}
                  <HelpTip
                    v-if="key === 'ssh' || key === 'mtproxy'"
                    :text="$t(key === 'ssh' ? 'transport.sshClient' : 'transport.mtClient')"
                  />
                  <v-icon
                    v-tooltip:top="$t('reset')"
                    :aria-label="$t('reset')"
                    icon="mdi-refresh"
                    @click="shuffle(key)"
                  />
                </v-col>
                <v-col class="credential-fields">
                  <v-text-field
                    v-if="key == 'ssh' || clientConfig[key].password != undefined"
                    v-model="clientConfig[key].password"
                    :label="$t('ops.clientPass')"
                    hide-details
                  />
                  <v-text-field
                    v-if="clientConfig[key].uuid != undefined"
                    v-model="clientConfig[key].uuid"
                    label="UUID"
                    hide-details
                  />
                  <v-text-field
                    v-if="key == 'vless'"
                    v-model="clientConfig[key].flow"
                    :label="$t('ops.clientFlow')"
                    hide-details
                  />
                  <v-text-field
                    v-if="key == 'hysteria'"
                    v-model="clientConfig[key].auth_str"
                    :label="$t('ops.clientAuth')"
                    hide-details
                  />
                  <v-text-field
                    v-if="key == 'ssh'"
                    v-model="clientConfig[key].public_key"
                    :label="$t('transport.authorizedKey')"
                    dir="ltr"
                    hide-details
                  />
                  <v-text-field
                    v-if="key == 'mtproxy'"
                    v-model="clientConfig[key].secret"
                    :label="$t('transport.mtSeed')"
                    dir="ltr"
                    maxlength="32"
                    hide-details
                  />
                  <v-text-field
                    v-if="key == 'snell'"
                    v-model="clientConfig[key].userkey"
                    :label="$t('ops.userKey')"
                    hide-details
                  />
                </v-col>
              </v-row>
            </v-window-item>
            <v-window-item value="t3">
              <v-row
                v-for="(lnk, index) in links"
                :key="index"
              >
                <v-col cols="auto">
                  {{ index + 1 }}
                </v-col>
                <v-col style="direction: ltr; overflow-y: hidden;">
                  {{ lnk.uri }}
                </v-col>
              </v-row>
              <div class="external-actions">
                <v-btn
                  color="primary"
                  @click="extLinks.push({ type: 'external', uri: ''})"
                >
                  {{ $t('actions.add') }} {{ $t('client.external') }}
                </v-btn>
                <v-btn
                  color="primary"
                  @click="subLinks.push({ type: 'sub', uri: ''})"
                >
                  {{ $t('actions.add') }} {{ $t('client.sub') }}
                </v-btn>
              </div>
              <v-row
                v-for="(lnk, index) in extLinks"
                :key="index"
              >
                <v-col>
                  <v-text-field
                    v-model="lnk.uri"
                    dir="ltr"
                    :label="$t('client.external') + ' ' + (index+1)"
                    append-icon="mdi-delete"
                    placeholder="<protocol>://<data>"
                    @click:append="extLinks.splice(index,1)"
                  />
                </v-col>
              </v-row>

              <v-row
                v-for="(lnk, index) in subLinks"
                :key="index"
              >
                <v-col>
                  <v-text-field
                    v-model="lnk.uri"
                    dir="ltr"
                    :label="$t('client.sub') + ' ' + (index+1)"
                    append-icon="mdi-delete"
                    placeholder="http[s]://<domain>[:]<port>/<path>"
                    @click:append="subLinks.splice(index,1)"
                  />
                </v-col>
              </v-row>
            </v-window-item>
            <v-window-item
              v-if="id"
              value="commerce"
            >
              <ClientCommerce
                :id="id"
                :key="id"
              />
            </v-window-item>
          </v-window>
        </v-container>
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn
          color="primary"
          variant="outlined"
          @click="closeModal"
        >
          {{ $t('actions.close') }}
        </v-btn>
        <v-btn
          color="primary"
          variant="tonal"
          :loading="loading"
          @click="saveChanges"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import ClientCommerce from "@/components/ClientCommerce.vue"
import FormatMask from '@/components/FormatMask.vue'
import { createClient, randomConfigs, updateConfigs, Link, shuffleConfigs } from '@/types/clients'
import Http from '@/plugins/httputil'
type Plan={Title:string,InboundIDs:string,GiB:number,Days:number,Policy?:{IPLimit:number,DeviceLimit:number,DeviceStrict:boolean,ConnectionLimit:number,UploadMbps:number,DownloadMbps:number,FirstUse:boolean,ResetDays:number}}
import DatePick from '@/components/DateTime.vue'
import { HumanReadable } from '@/plugins/utils'
import Data from '@/store/modules/data'
import { locale } from '@/locales'
import type { PropType } from 'vue'

// The per-protocol credentials of a client. The type is internal to
// @/types/clients, so it is taken from what builds one.
type ClientConfig = ReturnType<typeof randomConfigs>

// An inbound the client can be attached to, as the parent lists them.
interface InboundTag {
  title: string
  value: number
}

export default {
  components: { ClientCommerce, FormatMask, DatePick },
  props: {
    visible: { type: Boolean, required: true },
    id: { type: Number, required: true },
    inboundTags: { type: Array as PropType<InboundTag[]>, required: true },
    groups: { type: Array as PropType<string[]>, required: true },
  },
  emits: ['close'],
  data() {
    return {
      plans: [] as Plan[],
      billingDays: Array.from({ length: 31 }, (_, index) => index + 1),
      client: createClient(),
      title: "add",
      loading: false,
      tab: "t1",
      clientConfig: <ClientConfig>{},
      links: <Link[]>[],
      extLinks: <Link[]>[],
      subLinks: <Link[]>[],
    }
  },
  computed: {
    clientInbounds: {
      get() { return this.client.inbounds.length>0 ? [...this.client.inbounds].sort() : [] },
      set(v:number[]) { this.client.inbounds = v.length == 0 ?  [] : v.sort() }
    },
    expDate: {
      get() { return this.client.expiry},
      set(v:number) { this.client.expiry = v }
    },
    Volume: {
      get() { return this.client.volume == 0 ? 0 : (this.client.volume / (1024 ** 3)) },
      set(v:number) { this.client.volume = v > 0 ? v*(1024 ** 3) : 0 }
    },
    delayStart: {
      get() { return this.client.delayStart?? false },
      set(v:boolean) {
        this.client.delayStart = v
        this.client.resetDays = v ? 1 : 0
        if (v && !this.autoReset) this.client.expiry = 0
      }
    },
    autoReset: {
      get() { return this.client.autoReset?? false },
      set(v:boolean) {
        this.client.autoReset = v
        this.client.resetDays = v ? 1 : 0
        if (!v) this.client.nextReset = 0
      }
    },
    resetDays: {
      get() { return this.client.resetDays?? 1 },
      set(v:number|null) {
        if (!v) v = 1
        if (this.client.nextReset && this.client.nextReset > 0) {
          this.client.nextReset += (v-(this.client.resetDays?? 0))*24*60*60
        }
        this.client.resetDays = v
      }
    },
    up() :string { return HumanReadable.sizeFormat(this.client.up) },
    down() :string { return HumanReadable.sizeFormat(this.client.down) },
    total() :string { return HumanReadable.sizeFormat(this.client.down + this.client.up) },
    totalUp() :string { return HumanReadable.sizeFormat((this.client.totalUp ?? 0) + this.client.up) },
    totalDown() :string { return HumanReadable.sizeFormat((this.client.totalDown ?? 0) + this.client.down) },
    nextResetFormatted() :string {
      const ts = this.client.nextReset?? 0
      if (ts == 0) return '-'
      const date = new Date(ts*1000)
      return date.toLocaleString(locale)
    },
    percent() :number { return this.client.volume>0 ? Math.round((this.client.up + this.client.down) *100 / this.client.volume) : 0 },
    percentColor() :string { return (this.client.up+this.client.down) >= this.client.volume ? 'error' : this.percent>90 ? 'warning' : 'success' },
  },
  watch: {
    visible(newValue) {
      if (newValue) {
        this.updateData(this.$props.id)
      }
    },
  },
  methods: {
    async updateData(id: number) {
      if (id > 0) {
        this.loading = true
        const newData = await Data().loadClients(id)
        this.client = createClient(newData)
        this.title = "edit"
        this.clientConfig = <ClientConfig>this.client.config
        this.loading = false
      }
      else {
        this.client = createClient()
        this.title = "add"
        this.clientConfig = randomConfigs('client')
        if(this.visible){
          const {obj}=await Http.get<Plan[]>('api/plans')
          this.plans=obj?.filter(o=>!!o.InboundIDs)||[]
        }
      }
      this.links = this.client.links?.filter(l => l.type == 'local')?? []
      this.extLinks = this.client.links?.filter(l => l.type == 'external')?? []
      this.subLinks = this.client.links?.filter(l => l.type == 'sub')?? []
      this.tab = "t1"
      this.loading = false
    },
    closeModal() {
      this.updateData(0) // reset
      this.$emit('close')
    },
    applyPlan(o:Plan|null){
      if(!o)return
      const p=o.Policy
      Object.assign(this.client,{inbounds:o.InboundIDs.split(',').map(Number),volume:o.GiB*2**30,expiry:p?.FirstUse?0:Math.floor(Date.now()/1000)+o.Days*86400,
        delayStart:!!p?.FirstUse,resetDays:p?.FirstUse?o.Days:p?.ResetDays||0,autoReset:!!p?.ResetDays,nextReset:p?.ResetDays?Math.floor(Date.now()/1000)+p.ResetDays*86400:0,
        ipLimit:p?.IPLimit||0,connectionLimit:p?.ConnectionLimit||0,deviceLimit:p?.DeviceLimit||0,deviceStrict:!!p?.DeviceStrict,uploadMbps:p?.UploadMbps||0,downloadMbps:p?.DownloadMbps||0})
    },
    validLimit(value: unknown) {
      const n = Number(value)
      return (Number.isInteger(n) && n >= 0 && n <= 4294967295) || this.$t('error.invalidData')
    },
    async saveChanges() {
      for (const key of ['ipLimit', 'connectionLimit', 'deviceLimit', 'uploadMbps', 'downloadMbps'] as const) {
        if (this.validLimit(this.client[key] ?? 0) !== true) return
        this.client[key] = Number(this.client[key] || 0)
      }
      if (!this.$props.visible) return
      // check duplicate name
      const isDuplicateName = Data().checkClientName(this.$props.id, this.client.name)
      if (isDuplicateName) return

      // check if delayStart is true and autoReset is false, set expiry to 0
      if (this.client.delayStart && !this.client.autoReset) this.client.expiry = 0

      // save data
      this.loading = true
      this.client.config = updateConfigs(this.clientConfig, this.client.name)
      this.client.links = [
                        ...this.extLinks.filter(l => l.uri != ''),
                        ...this.subLinks.filter(l => l.uri != '')]
      const success = await Data().save("clients", this.$props.id == 0 ? "new" : "edit", this.client)
      if (success) this.closeModal()
      this.loading = false
    },
    setDate(newDate:number){
      this.client.expiry = newDate
    },
    setAllInbounds(){
      this.client.inbounds = this.inboundTags.map(i => i.value).sort()
    },
    shuffle(k?:string) {
      shuffleConfigs(this.clientConfig, k)
    },
    resetUsage(){
      this.client.totalUp = (this.client.totalUp ?? 0) + this.client.up
      this.client.totalDown = (this.client.totalDown ?? 0) + this.client.down
      this.client.up = 0
      this.client.down = 0
    }
  },
}

</script>
