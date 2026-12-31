<template>
  <v-row>
    <v-col
      cols="12"
      sm="4"
    >
      <v-select
        v-model="transport.mode"
        :items="['auto', 'packet-up', 'stream-up', 'stream-one']"
        :label="$t('transport.xMode')"
        hide-details
      >
        <template #append>
          <HelpTip :text="$t('transport.xHelp')" />
        </template>
      </v-select>
    </v-col>
    <v-col
      cols="12"
      sm="4"
    >
      <v-text-field
        v-model="transport.host"
        :label="$t('transport.host')"
        dir="ltr"
        hide-details
      />
    </v-col>
    <v-col
      cols="12"
      sm="4"
    >
      <v-text-field
        v-model="transport.path"
        :label="$t('transport.path')"
        dir="ltr"
        hide-details
      />
    </v-col>
  </v-row>
  <details class="mt-4">
    <summary class="mb-4">
      XHTTP · {{ $t('transport.xAdvanced') }}
      <HelpTip :text="$t('transport.xRanges')" />
    </summary>
    <v-row>
      <v-col
        v-for="field in ranges"
        :key="field.key"
        cols="12"
        sm="4"
      >
        <v-text-field
          :model-value="transport[field.key]"
          :label="$t('transport.' + field.label)"
          :placeholder="field.hint"
          dir="ltr"
          hide-details
          @update:model-value="transport[field.key] = $event?.trim() || undefined"
        />
      </v-col>
      <v-col
        cols="12"
        sm="6"
      >
        <v-switch
          v-if="inbound"
          v-model="transport.no_sse_header"
          :label="$t('transport.xSSE')"
          hide-details
        />
        <v-switch
          v-else
          v-model="transport.no_grpc_header"
          :label="$t('transport.xGRPC')"
          hide-details
        />
      </v-col>
      <template v-if="inbound">
        <v-col
          cols="12"
          sm="6"
        >
          <v-combobox
            v-model="transport.trusted_proxies"
            :label="$t('transport.xProxy')"
            :delimiters="[',',' ']"
            multiple
            chips
            closable-chips
            hide-details
            @update:model-value="clearUnusedHeader"
          >
            <template #append>
              <HelpTip :text="$t('transport.xTrust')" />
            </template>
          </v-combobox>
        </v-col>
        <v-col
          v-if="transport.trusted_proxies?.length"
          cols="12"
          sm="6"
        >
          <v-text-field
            v-model="transport.client_ip_header"
            :label="$t('transport.xIP')"
            placeholder="X-Forwarded-For"
            dir="ltr"
            hide-details
          />
        </v-col>
      </template>
    </v-row>
    <Headers
      :data="transport"
      default-name="X-Custom"
    />
  </details>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Transport, XHTTP } from '@/types/transport'
import Headers from '../Headers.vue'

defineProps<{ inbound: boolean }>()
const model = defineModel<Transport>('transport', { required: true })
const transport = computed(() => model.value as XHTTP)
const ranges = [
  { key: 'x_padding_bytes', label: 'xPadding', hint: '100-1000' },
  { key: 'sc_max_each_post_bytes', label: 'xPost', hint: '1000000' },
  { key: 'sc_min_posts_interval_ms', label: 'xInterval', hint: '30' },
] as const
function clearUnusedHeader(value: string[]) {
  if (!value?.length) delete transport.value.client_ip_header
}
</script>
