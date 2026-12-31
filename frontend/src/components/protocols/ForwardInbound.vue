<template>
  <v-card>
    <v-card-text>
      <v-card-subtitle class="mb-3">
        {{ ssh ? 'SSH' : 'MTProxy' }}
        <HelpTip :text="$t(ssh ? 'transport.sshInfo' : 'transport.mtInfo')" />
      </v-card-subtitle>
      <v-row v-if="ssh">
        <v-col
          cols="12"
          sm="4"
        >
          <v-text-field
            v-model.number="ssh.max_auth_tries"
            type="number"
            min="1"
            max="10"
            hide-details
            :label="$t('transport.tries')"
          />
        </v-col>
        <v-col
          v-if="ssh.fingerprint"
          cols="12"
          sm="8"
        >
          <v-text-field
            :model-value="ssh.fingerprint"
            :label="$t('transport.keyPrint')"
            readonly
            dir="ltr"
            hide-details
          />
        </v-col>
        <v-col cols="12">
          <v-textarea
            v-model="ssh.host_key"
            rows="2"
            dir="ltr"
            autocomplete="off"
            spellcheck="false"
            hide-details
            :label="$t('transport.hostImport')"
          />
        </v-col>
      </v-row>
      <v-row v-if="mt">
        <v-col
          cols="12"
          sm="6"
        >
          <v-text-field
            v-model.trim="mt.server_name"
            :label="$t('transport.mtHost')"
            dir="ltr"
            hide-details
          />
        </v-col>
        <v-col
          cols="12"
          sm="6"
        >
          <v-text-field
            v-model.number="mt.idle_timeout_seconds"
            type="number"
            min="30"
            max="86400"
            :label="$t('transport.mtIdle')"
            hide-details
          />
        </v-col>
        <v-col cols="12">
          <v-switch
            v-model="mt.auto_update"
            :label="$t('transport.mtRefresh')"
            hide-details
          />
        </v-col>
      </v-row>
    </v-card-text>
  </v-card>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import type { Inbound, MTProxy, SSHServer } from '@/types/inbounds'

const props = defineProps<{ data: Inbound }>()
const ssh = computed(() => props.data.type === 'ssh' ? props.data as SSHServer : null)
const mt = computed(() => props.data.type === 'mtproxy' ? props.data as MTProxy : null)
</script>
