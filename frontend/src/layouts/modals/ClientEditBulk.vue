<template>
  <v-dialog
    transition="dialog-bottom-transition"
    width="800"
  >
    <v-card class="rounded-lg">
      <v-card-title>
        {{ $t('actions.editbulk') }}
      </v-card-title>
      <v-divider />
      <v-card-text>
        <v-container style="padding: 0;">
          <v-card
            :subtitle="$t('actions.action')"
            class="mb-4"
          >
            <v-card-text>
              <v-row>
                <v-col
                  cols="12"
                  sm="6"
                  md="4"
                >
                  <v-select
                    v-model="actionMode"
                    :items="actionModes"
                    :label="$t('actions.action')"
                    hide-details
                    @update:model-value="onActionChange"
                  />
                </v-col>
              </v-row>
              <v-row v-if="actionMode === 'change_limits'">
                <v-col
                  cols="12"
                  sm="6"
                  md="4"
                >
                  <v-text-field
                    v-model.number="editData.addDays"
                    type="number"
                    :label="$t('bulk.addDays')"
                    :suffix="$t('date.d')"
                    hide-details
                  />
                </v-col>
                <v-col
                  cols="12"
                  sm="6"
                  md="4"
                >
                  <v-text-field
                    v-model.number="editData.addVolume"
                    type="number"
                    :label="$t('bulk.addVolume')"
                    :suffix="$t('stats.GB')"
                    hide-details
                  />
                </v-col>
                <v-col
                  cols="12"
                  sm="6"
                  md="4"
                >
                  <v-switch
                    v-model="editData.enable"
                    :label="$t('enable')"
                    color="primary"
                    hide-details
                  />
                </v-col>
              </v-row>
              <div v-if="actionMode === 'connection_limits'">
                <v-checkbox
                  v-model="replaceFormats"
                  :label="$t('release.replace')"
                  hide-details
                >
                  <template #append>
                    <HelpTip :text="$t('release.replaceHelp')" />
                  </template>
                </v-checkbox>
                <FormatMask
                  v-if="replaceFormats"
                  v-model="disabledFormats"
                />
              </div>
              <v-row v-if="actionMode === 'connection_limits'">
                <v-col
                  v-for="key in limitKeys"
                  :key="key"
                  cols="12"
                  sm="6"
                >
                  <v-text-field
                    v-model="limits[key]"
                    type="number"
                    min="0"
                    max="4294967295"
                    step="1"
                    :label="$t('client.' + key)"
                  >
                    <template #append>
                      <HelpTip :text="$t('bulk.limitHint')+' '+$t('release.'+key+'Help')" />
                    </template>
                  </v-text-field>
                </v-col>
              </v-row>
              <v-row v-if="actionMode === 'add_inbounds' || actionMode === 'remove_inbounds'">
                <v-col
                  cols="12"
                  sm="8"
                >
                  <v-select
                    v-model="editData.inboundTags"
                    :items="inboundTags"
                    :label="$t('client.inboundTags')"
                    multiple
                    chips
                    hide-details
                  />
                </v-col>
              </v-row>
            </v-card-text>
          </v-card>

          <!-- Section two: Clients (like init users in Inbound modal) -->
          <Users
            :clients="clients"
            :data="selectedClients"
          />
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
          :disabled="!validLimits || selectedClients.model != 'all' && selectedClients.values.length == 0"
          @click="saveChanges"
        >
          {{ $t('actions.save') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import FormatMask from '@/components/FormatMask.vue'
import Users from '@/components/Users.vue'
import { i18n } from '@/locales'
import Data from '@/store/modules/data';
import { Client } from '@/types/clients';
import type { PropType } from 'vue'

// An inbound the clients can be attached to, as the parent lists them.
interface InboundTag {
  title: string
  value: number
}

export default {
  components: { FormatMask, Users },
  props: {
    visible: { type: Boolean, required: true },
    clients: { type: Array as PropType<Client[]>, required: true },
    inboundTags: { type: Array as PropType<InboundTag[]>, required: true },
  },
  emits: ['close'],
  data() {
    return {
      loading: false,
      actionMode: 'change_limits', replaceFormats:false, disabledFormats:0,
      limits: {ipLimit: '', connectionLimit: '', deviceLimit:'',uploadMbps:'',downloadMbps:''},
      limitKeys: ['ipLimit', 'connectionLimit', 'deviceLimit', 'uploadMbps', 'downloadMbps'] as const,
      actionModes: [
        { title: i18n.global.t('bulk.connectionLimits'), value: 'connection_limits' },
        { title: i18n.global.t('bulk.changeLimits'), value: 'change_limits' },
        { title: i18n.global.t('bulk.addInbounds'), value: 'add_inbounds' },
        { title: i18n.global.t('bulk.removeInbounds'), value: 'remove_inbounds' },
        { title: i18n.global.t('actions.delbulk'), value: 'delete_bulk' },
      ],
      editData: {
        enable: true,
        addDays: 0,
        addVolume: 0,
        inboundTags: [] as number[],
      },
      selectedClients: {
        model: 'none',
        // Group names when picking by group, client ids when picking clients.
        values: [] as (string | number)[],
      },
    }
  },
  computed: {
    validLimits(): boolean {
      if (this.actionMode !== 'connection_limits') return true
      const values = Object.values(this.limits).filter(v => v !== '' && v != null)
      return (this.replaceFormats || values.length > 0) && values.every(v => /^\d+$/.test(String(v)) && Number(v) <= 4294967295)
    },
  },
  watch: {
    visible(newVal) {
      if (newVal) {
        this.actionMode = 'change_limits'
        this.replaceFormats=false
        this.disabledFormats=0
        this.limits = { ipLimit: '', connectionLimit: '', deviceLimit:'',uploadMbps:'',downloadMbps:'' }
        this.editData = { enable: true, addDays: 0, addVolume: 0, inboundTags: [] }
        this.selectedClients = { model: 'none', values: [] }
      }
    },
  },
  methods: {
    onActionChange() {
      this.editData.inboundTags = []
    },
    closeModal() {
      this.$emit('close')
    },
    getTargetClients(): Client[] {
      const clients = this.clients ?? []
      switch (this.selectedClients.model) {
        case 'all':
          return clients
        case 'group':
          return clients
            .filter(c => this.selectedClients.values.includes(c.group))
        case 'client':
          return clients.filter(c => c.id != undefined && this.selectedClients.values.includes(c.id))
        default:
          return []
      }
    },
    async saveChanges() {
      if (!this.validLimits) return
      this.loading = true
      if (this.actionMode === 'connection_limits') {
        const patch: { ids: number[],disabledFormats?:number, ipLimit?: number, connectionLimit?: number, deviceLimit?: number,uploadMbps?:number, downloadMbps?:number } = {
          ids: this.getTargetClients().flatMap(client => client.id == null ? [] : [client.id]),
        }
        if (this.replaceFormats) patch.disabledFormats=this.disabledFormats
        for (const key of this.limitKeys) {
          const value = this.limits[key]
          if (value !== '' && value != null) patch[key] = Number(value)
        }
        try {
          if (await Data().save('clients', 'setLimits', patch)) this.closeModal()
        } finally {
          this.loading = false
        }
        return
      }
      // Deep copies. getTargetClients returns the store's own objects, so the
      // edits below were applied to the live list the moment they were typed:
      // a cancelled dialog, or a save that failed, left the table showing
      // values that were never written.
      const targetClients: Client[] = JSON.parse(JSON.stringify(this.getTargetClients()))
      switch (this.actionMode) {
        case 'change_limits':
          targetClients.forEach((c: Client) => {
            if (this.editData.addVolume != 0 && c.volume > 0)
              c.volume += this.editData.addVolume*(1024 ** 3)
            if (this.editData.addDays != 0 && c.expiry > 0)
              c.expiry += this.editData.addDays*(24 * 60 * 60)
            if (this.editData.enable)
              c.enable = (c.volume == 0 || c.up + c.down < c.volume) && (c.expiry == 0 || c.expiry > Date.now()/1000)
          })
          break
        case 'add_inbounds':
          targetClients.forEach((c: Client) => {
            this.editData.inboundTags.forEach((t: number) => {
              if (!c.inbounds.includes(t)) {
                c.inbounds.push(t)
              }
            })
            c.inbounds = c.inbounds.sort()
          })
          break
        case 'remove_inbounds':
          targetClients.forEach((c: Client) => {
            c.inbounds = c.inbounds.filter((i: number) => !this.editData.inboundTags.includes(i))
          })
          break
        case 'delete_bulk': {
          const success = await Data().save("clients", "delbulk", targetClients.map((c: Client) => c.id))
          if (success) this.closeModal()
          this.loading = false
          return
        }
      }
      const success = await Data().save("clients", 'editbulk', targetClients)
      if (success) this.closeModal()
      this.loading = false
    },
  },
}
</script>
