<template>
  <div
    class="dns-server"
    role="group"
    :aria-label="label"
  >
    <div class="server-label">
      {{ label }}
    </div>
    <v-select
      v-model="data.type"
      hide-details
      :label="$t('type')"
      :items="['udp','tcp','local','tls','quic','h3']"
      @update:model-value="updateType($event)"
    />
    <template v-if="data.type !== 'local'">
      <v-text-field
        v-model="data.server"
        :label="$t('in.addr')"
        hide-details
      />
      <v-text-field
        v-model.number="data.server_port"
        :label="$t('in.port')"
        type="number"
        min="1"
        max="65535"
        hide-details
      />
    </template>
  </div>
</template>

<script setup lang="ts">
// The one DNS server entry this row edits.
interface DnsServer {
  type?: string
  server?: string
  server_port?: number
}

// The parent owns the object and this component edits it in place, so it is a
// model rather than a plain prop.
const data = defineModel<DnsServer>('data', { required: true })

defineProps<{
  label: string
}>()

function updateType(t: string) {
  if (t == 'local') {
    delete data.value.server
    delete data.value.server_port
  }
}
</script>

<style scoped>
.dns-server {
  display: grid;
  gap: 16px 18px;
  min-width: 0;
  align-items: center;
}
.dns-server > * { min-width: 0; }
.server-label {
  grid-column: 1 / -1;
  font-size: .9rem;
  font-weight: 600;
}
@container (min-width: 34rem) {
  .dns-server { grid-template-columns: 1fr 2fr 1fr; }
}
@container (min-width: 46rem) {
  .dns-server { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
</style>
