<template>
  <v-dialog
    :model-value="true"
    max-width="730"
    scrollable
    @update:model-value="emit('close')"
  >
    <v-card>
      <v-card-title class="d-flex align-center ga-2">
        <v-icon icon="mdi-archive-clock-outline" />
        <span class="text-wrap">{{ $t('cleanup.title') }}</span>
        <v-spacer />
        <v-btn
          icon="mdi-close"
          variant="text"
          :aria-label="$t('actions.close')"
          @click="emit('close')"
        />
      </v-card-title>
      <v-divider />
      <v-progress-linear
        v-if="busy"
        indeterminate
      />
      <v-card-text v-if="policy">
        <div class="fields">
          <v-switch
            v-model="policy.Enabled"
            :label="$t('cleanup.enable')"
            hide-details
          >
            <template #append>
              <HelpTip :text="$t('cleanup.help')" />
            </template>
          </v-switch>
          <v-text-field
            v-model.number="policy.Days"
            type="number"
            min="1"
            max="3650"
            :label="$t('cleanup.grace')"
            density="compact"
            hide-details="auto"
            :rules="[() => valid || '1–3650']"
          />
          <v-autocomplete
            v-model="policy.Exclude"
            :items="clients"
            item-title="name"
            item-value="id"
            :label="$t('cleanup.exclude')"
            multiple
            chips
            closable-chips
            density="compact"
            hide-details
          />
          <v-autocomplete
            v-model="policy.Groups"
            :items="groups.filter(Boolean)"
            :label="$t('cleanup.groups')"
            multiple
            chips
            closable-chips
            density="compact"
            hide-details
          />
        </div>
        <div class="d-flex align-center flex-wrap ga-2 my-3">
          <v-icon
            size="small"
            icon="mdi-bell-clock-outline"
          />
          <span v-if="valid">{{ $t('cleanup.warning', { days: policy.Days / 2 }) }}</span>
        </div>
        <div class="d-flex flex-wrap ga-2 align-center mb-3">
          <v-btn
            :disabled="busy || !valid"
            @click="run('cleanupPreview')"
          >
            {{ $t('cleanup.preview') }}
          </v-btn>
          <v-btn
            color="primary"
            :disabled="busy || !valid"
            @click="run('cleanupSave')"
          >
            {{ $t('actions.save') }}
          </v-btn>
        </div>
        <details
          v-for="section in sections"
          :key="section.label"
          class="archive"
          :open="section.preview"
        >
          <summary>{{ section.label }} · {{ section.rows.length }}</summary>
          <div class="list">
            <div
              v-for="row in section.rows"
              :key="row.ID"
              class="account"
            >
              <bdi>{{ row.Name }}</bdi>
              <span>{{ row.Group }}</span>
              <span v-if="section.preview">{{ $t('cleanup.earliest') }} {{ new Date(row.Deadline * 1000).toLocaleDateString() }}</span>
              <v-btn
                v-else
                size="small"
                :disabled="busy"
                @click="run('cleanupRestore', row.ID)"
              >
                {{ $t('cleanup.restore') }}
              </v-btn>
            </div>
          </div>
        </details>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>
<script setup lang="ts">
import { computed, ref } from 'vue'
import { operation } from '@/plugins/operations'
import { i18n } from '@/locales'
import { push } from 'notivue'
import Data from '@/store/modules/data'
type Policy = { Enabled: boolean, Days: number, Exclude: number[], Groups: string[] }
type Row = { ID: number, Name: string, Group: string, Deadline: number }
type State = { Policy: Policy, Preview: Row[], Archived: Row[] }
defineProps<{ clients: {id: number, name: string}[], groups: string[] }>()
const emit = defineEmits<{ close: [] }>()
const policy = ref<Policy>()
const busy = ref(false)
const preview = ref<Row[]>([])
const archived = ref<Row[]>([])
const valid = computed(() => !!policy.value && Number.isInteger(policy.value.Days) && policy.value.Days >= 1 && policy.value.Days <= 3650)
const sections = computed(() => [
  {label: i18n.global.t('cleanup.candidates'), rows: preview.value, preview: true},
  {label: i18n.global.t('cleanup.archived'), rows: archived.value, preview: false},
])
async function run(action: string, client = 0) {
  busy.value = true
  try {
    const result = await operation<State>(action, { Payload: policy.value, Client: client })
    if (!result) {
      if (!policy.value) emit('close')
      return
    }
    if (!policy.value) policy.value = result.Policy
    preview.value = result.Preview
    archived.value = result.Archived
    if (action === 'cleanupRestore') await Data().loadData()
    if (action === 'cleanupSave' || action === 'cleanupRestore') push.success({ message: i18n.global.t('success') })
  } finally {
    busy.value = false
  }
}
void run('cleanupStatus')
</script>
<style scoped>
.fields { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,15rem),1fr)); gap:1rem; align-items:center }
.archive { padding:.85rem 1rem; margin-block:.7rem; border:1px solid rgba(var(--v-theme-on-surface),.14); background:rgba(var(--v-theme-on-surface),.035); border-radius:16px }
summary { cursor:pointer; font-weight:600 }
.list { max-height:30vh; overflow:auto }
.account { display:flex; flex-wrap:wrap; align-items:center; gap:.6rem; padding-block:.6rem; font-size:.92em; overflow-wrap:anywhere }
.account > :last-child { margin-inline-start:auto }
</style>
