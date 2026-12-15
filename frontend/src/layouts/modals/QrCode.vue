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
          <v-tab value="link">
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
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>{{ $t('setting.sub') }}</v-chip><br>
                  <QrcodeVue
                    :value="clientSub"
                    :size="size"
                    :margin="1"
                    style="border-radius: 1rem; cursor: copy;"
                    @click="copyToClipboard(clientSub)"
                  />
                </v-col>
              </v-row>
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>{{ $t('setting.jsonSub') }}</v-chip><br>
                  <QrcodeVue
                    :value="clientSub + '?format=json'"
                    :size="size"
                    :margin="1"
                    style="border-radius: 1rem; cursor: copy;"
                    @click="copyToClipboard(clientSub + '?format=json')"
                  />
                </v-col>
              </v-row>
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>{{ $t('setting.clashSub') }}</v-chip><br>
                  <QrcodeVue
                    :value="clientSub + '?format=clash'"
                    :size="size"
                    :margin="1"
                    style="border-radius: 1rem; cursor: copy;"
                    @click="copyToClipboard(clientSub + '?format=clash')"
                  />
                </v-col>
              </v-row>
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>SING-BOX ({{ $t('ops.scan') }})</v-chip><br>
                  <QrcodeVue
                    :value="singbox"
                    :size="size"
                    :margin="1"
                    style="border-radius: .8rem; cursor: not-allowed;"
                  />
                </v-col>
              </v-row>
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>HAPP ({{ $t('ops.scan') }})</v-chip><br>
                  <QrcodeVue
                    :value="happ"
                    :size="size"
                    :margin="1"
                    style="border-radius: .8rem; cursor: not-allowed;"
                  />
                </v-col>
              </v-row>
              <v-row>
                <v-col style="text-align: center;">
                  <v-chip>GHOSTLANE ({{ $t('ops.scan') }})</v-chip><br>
                  <QrcodeVue
                    :value="ghostlane"
                    :size="size"
                    :margin="1"
                    style="border-radius: .8rem; cursor: not-allowed;"
                  />
                </v-col>
              </v-row>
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
                  style="border-radius: .5rem; cursor: copy;"
                  @click="copyToClipboard(l.uri)"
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
      loading: false,
      loadSequence: 0,
    }
  },
  computed: {
    clientSub() {
      return this.client.subscriptionURL ?? ""
    },
    singbox() {
      const url = this.clientSub + "?format=json"
      return "sing-box://import-remote-profile?url=" +  encodeURIComponent(url) + "#" + this.client.name
    },
    // Happ takes the subscription URL as it is, unencoded, after happ://add/.
    happ() {
      return "happ://add/" + this.clientSub + "?format=happ"
    },
    // Ghostlane takes the subscription URL the same way and reads the plain links.
    ghostlane() {
      return "ghostlane://add/" + this.clientSub
    },
    clientLinks() {
      return this.client.links?? []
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
    async changeLink(action: string) {
      if (this.loading || !window.confirm(this.$t('actions.' + action) + '? ' + this.$t('linkEffect.' + action))) return
      this.loading = true
      try { await Data().save('clients', action, this.id) } finally { await this.load() }
    },
    async load() {
      this.loading = true
      const sequence = ++this.loadSequence
      this.client = <Client>{}
      try {
        const client = await Data().loadClients(this.id, true)
        if (sequence === this.loadSequence) this.client = client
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