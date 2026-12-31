<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="400"
  >
    <v-card
      id="qrcode-modal"
      class="rounded-lg"
      :loading="loading"
    >
      <v-card-title>
        <v-row>
          <v-col>QR</v-col>
          <v-spacer />
          <v-col cols="auto">
            <v-icon
              :aria-label="$t('actions.close')"
              icon="mdi-close-box"
              @click="$emit('close')"
            />
          </v-col>
        </v-row>
      </v-card-title>
      <v-divider />
      <v-skeleton-loader
        v-if="loading"
        class="mx-auto border"
        width="80%"
        type="text, image, divider, text, image"
      />
      <v-card-text
        v-if="!loading"
        style="overflow-y: auto; padding: 0"
      >
        <v-tabs
          v-model="tab"
          density="compact"
          fixed-tabs
          align-tabs="center"
        >
          <v-tab value="sub">
            {{ $t('setting.sub') }}
          </v-tab>
          <v-tab
            v-if="clientLinks.length"
            value="link"
          >
            {{ $t('client.links') }}
          </v-tab>
        </v-tabs>
        <v-window
          v-model="tab"
          style="margin-top: 10px;"
        >
          <v-window-item value="sub">
            <template v-if="client.subscriptionURL">
              <div
                v-if="client.subscriptionURL"
                class="d-flex flex-wrap justify-center ga-2 pa-2"
              >
                <v-btn
                  v-if="client.portalURL"
                  :href="client.portalURL"
                  target="_blank"
                  rel="noreferrer"
                >
                  {{ $t('client.subscriberPage') }}
                </v-btn>
                <v-btn
                  v-if="client.portalURL"
                  @click="copyToClipboard(client.portalURL)"
                >
                  {{ $t('client.copyPage') }}
                </v-btn>
                <v-btn
                  v-if="client.subscriptionMode === 'legacy'"
                  @click="changeLink('migrateLink')"
                >
                  {{ $t('actions.migrateLink') }}
                </v-btn>
                <v-btn
                  v-else
                  @click="changeLink('rotateLink')"
                >
                  {{ $t('actions.rotateLink') }}
                </v-btn>
                <v-btn
                  v-if="client.subscriptionMode === 'transition'"
                  @click="changeLink('disableLegacy')"
                >
                  {{ $t('actions.disableLegacy') }}
                </v-btn>
              </div>
              <div class="pa-4 text-center">
                <v-btn
                  v-if="client.appCenter"
                  :href="client.appCenter"
                  target="_blank"
                  rel="noreferrer"
                >
                  {{ $t('release.appCenter') }}
                </v-btn>
                <p v-if="!client.imports?.length">
                  {{ $t('release.noneEligible') }}
                </p>
                <section
                  v-for="{group,choices,app} in importGroups"
                  :key="group"
                  class="my-6"
                >
                  <div
                    v-if="choices.length>1"
                    class="d-flex flex-wrap justify-center ga-2 mb-3"
                  >
                    <v-btn
                      v-for="choice in choices"
                      :key="choice.ID"
                      :aria-pressed="app.ID===choice.ID"
                      size="small"
                      :variant="app.ID===choice.ID?'tonal':'text'"
                      @click="targets[group]=choice.ID"
                    >
                      {{ choice.ID==='links' ? $t('release.plainLinks') : choice.Name }}
                    </v-btn>
                  </div>
                  <component
                    :is="app.URL ? 'button' : 'div'"
                    :type="app.URL ? 'button' : undefined"
                    class="profile-qr"
                    :aria-label="app.URL ? $t('release.Copy')+' · '+app.Name : undefined"
                    @click="app.URL && copyToClipboard(app.URL)"
                  >
                    <strong>{{ app.ID==='links' ? $t('release.plainLinks') : app.Name }}</strong>
                    <v-chip
                      v-if="app.Code && !app.URL && !app.Launch"
                      size="small"
                      color="primary"
                    >
                      {{ $t('ops.scan') }}
                    </v-chip>
                    <QrcodeVue
                      v-if="app.Code"
                      :value="app.Code"
                      :size="size"
                      :margin="4"
                    />
                  </component>
                  <div class="d-flex flex-wrap justify-center ga-2 mt-2">
                    <v-btn
                      v-if="app.Launch"
                      :href="app.Launch"
                    >
                      {{ $t('release.Open') }}
                    </v-btn>
                    <v-btn
                      variant="text"
                      @click="preview(app.ID)"
                    >
                      {{ $t('release.preview') }}
                    </v-btn>
                  </div>
                  <div v-if="selected===app.ID && report">
                    <p>{{ $t('release.localOnly') }}</p>
                    <p
                      v-if="!Object.values(report).includes('included')"
                      class="text-warning"
                    >
                      {{ $t('release.empty') }}
                    </p>
                    <p
                      v-for="(reason,tag) in report"
                      :key="tag"
                    >
                      {{ tag }} · {{ $t('release.'+reason) }}
                    </p>
                  </div>
                </section>
              </div>
            </template>
          </v-window-item>
          <v-window-item value="link">
            <v-row
              v-for="(l, index) in clientLinks"
              :key="index"
            >
              <v-col style="text-align: center;">
                <v-chip>{{ l.remark?? $t('client.' + l.type) }}</v-chip><br>
                <QrcodeVue
                  :value="l.uri"
                  :size="size"
                  :margin="1"
                  :style="{ cursor: canCopy(l.uri) ? 'copy' : 'default' }"
                  @click="canCopy(l.uri) && copyToClipboard(l.uri)"
                />
              </v-col>
            </v-row>
          </v-window-item>
        </v-window>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import {operation} from '@/plugins/operations'
import QrcodeVue from 'qrcode.vue'
import Data from '@/store/modules/data'
import Clipboard from 'clipboard'
import { i18n } from '@/locales'
import { push } from 'notivue'
import { Client } from '@/types/clients'

export default {
  components: { QrcodeVue },
  props: {
    id: { type: Number, required: true },
    visible: { type: Boolean, required: true },
  },
  emits: ['close'],
  data() {
    return {
      tab: "sub",
      client: <Client>{},
      targets: {} as Record<string,string>,
      loading: false,
      loadSequence: 0,selected:"",report:undefined as Record<string,string>|undefined,
    }
  },
  computed: {
    importGroups() {
      const byGroup = new Map<string, NonNullable<Client['imports']>>()
      for (const app of this.client.imports ?? []) {
        const key = app.Group || app.ID
        if (!byGroup.has(key)) byGroup.set(key, [])
        byGroup.get(key)!.push(app)
      }
      return Array.from(byGroup, ([group, choices]) => ({
        group, choices, app: choices.find(item => item.ID === this.targets[group]) ?? choices[0],
      }))
    },
    clientLinks() {
      const plain = this.client.imports?.some(a => a.ID === 'links' && a.Code)
        ? (this.client.links ?? []).filter(l => !l.uri.startsWith('tg://proxy?')) : []
      const telegram = (this.client.telegramQR ?? []).map((uri, index) => ({
        type: 'local' as const, uri, remark: 'Telegram · MTProxy ' + (index + 1),
      }))
      return [...plain, ...telegram]
    },
    size() {
      if (window.innerWidth > 380) return 300
      if (window.innerWidth > 330) return 280
      return 250
    }
  },
  watch: {
    visible(v) {
      if (v) {
        this.tab = "sub"
        this.load()
      }
    },
  },
  methods: {
    canCopy(uri: string) {
      return uri.startsWith('tg://proxy?') ? this.client.telegramProxies?.includes(uri)
        : !!this.client.imports?.find(app => app.ID === 'links')?.URL
    },
    async preview(ID:string){
      this.selected=ID
      this.report=undefined
      const result=await operation<Record<string,string>>('preview',{Client:this.id,ID})
      if(this.selected===ID)this.report=result
    },
    async changeLink(action: string) {
      if (this.loading || !window.confirm(this.$t('actions.' + action) + '? ' + this.$t('linkEffect.' + action))) return
      this.loading = true
      try { await Data().save('clients', action, this.id) } finally { await this.load() }
    },
    async load() {
      this.loading = true
      const sequence = ++this.loadSequence
      this.targets={}
      this.selected=""
      this.client = <Client>{}
      try {
        const client = await Data().loadClients(this.id, true)
        if (sequence === this.loadSequence) {
          this.client = client
          if (!client.imports?.length && client.telegramQR?.length) this.tab = 'link'
        }
      } finally {
        if (sequence === this.loadSequence) this.loading = false
      }
    },
    copyToClipboard(txt:string) {
      const hiddenButton = document.createElement('button')
      hiddenButton.className = 'clipboard-btn'
      document.body.appendChild(hiddenButton)

      const clipboard = new Clipboard('.clipboard-btn', {
        text: () => txt,
        container: document.getElementById('qrcode-modal')?? undefined
      });

      clipboard.on('success', () => {
        clipboard.destroy()
        push.success({
          message: i18n.global.t('success') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      clipboard.on('error', () => {
        clipboard.destroy()
        push.error({
          message: i18n.global.t('failed') + ": " + i18n.global.t('copyToClipboard'),
          duration: 5000,
        })
      })

      // Perform click on hidden button to trigger copy
      hiddenButton.click()
      document.body.removeChild(hiddenButton)
    }
  }
}
</script>
<style scoped>
.profile-qr { display:flex; flex-direction:column; align-items:center; gap:8px; max-width:100%; margin:auto; }
button.profile-qr { background:transparent; color:inherit; border:0; padding:0; cursor:copy; border-radius:14px; }
button.profile-qr:hover strong { color:rgb(var(--v-theme-primary)); }
.profile-qr :deep(canvas) { border-radius:14px; max-width:100%; height:auto !important; }
</style>
