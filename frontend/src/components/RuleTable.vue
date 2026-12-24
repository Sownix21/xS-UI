<template>
  <v-table
    density="compact"
    class="rule-table"
    :aria-label="object === 'rules' ? $t('pages.rules') : $t('dns.rule.title')"
  >
    <thead>
      <tr>
        <th class="narrow" />
        <th class="narrow">
          #
        </th>
        <th class="narrow">
          {{ $t('enable') }}
        </th>
        <th>{{ $t('rule.name') }}</th>
        <template v-if="!smAndDown">
          <th>{{ $t('rule.conditions') }}</th>
          <th>{{ $t('admin.action') }}</th>
        </template>
        <th class="narrow" />
      </tr>
    </thead>
    <tbody ref="body">
      <tr
        v-for="(row, index) in shown"
        :key="row.id"
        :class="{ 'rule-disabled': row.enable === false }"
      >
        <td class="narrow">
          <v-icon
            class="rule-handle"
            icon="mdi-drag-vertical"
            :title="$t('actions.sort')"
          />
        </td>
        <td class="narrow">
          {{ index + 1 }}
        </td>
        <td class="narrow rule-switch">
          <v-switch
            :model-value="row.enable !== false"
            :disabled="saving"
            :aria-label="[$t('enable'), row.name || index + 1].join(' · ')"
            color="success"
            density="compact"
            hide-details
            @update:model-value="(val: unknown) => toggle(row, !!val)"
          />
        </td>
        <td class="rule-name">
          <bdi>{{ row.name || '—' }}</bdi>
          <template v-if="smAndDown">
            <RuleConditions
              :rule="row.rule"
              :action-keys="actionKeys"
            />
            <div
              class="rule-result"
              dir="ltr"
            >
              {{ result(row) }}
            </div>
          </template>
        </td>
        <template v-if="!smAndDown">
          <td class="rule-conditions">
            <RuleConditions
              :rule="row.rule"
              :action-keys="actionKeys"
            />
          </td>
          <td>
            <bdi dir="ltr">{{ result(row) }}</bdi>
          </td>
        </template>
        <td class="narrow action-cell">
          <div class="rule-actions">
            <v-btn
              :aria-label="$t('actions.edit')"
              :title="$t('actions.edit')"
              icon="mdi-pencil"
              variant="text"
              size="small"
              density="comfortable"
              @click="emit('edit', row.id)"
            />
            <v-btn
              :aria-label="$t('actions.del')"
              :title="$t('actions.del')"
              icon="mdi-delete"
              color="error"
              variant="text"
              size="small"
              density="comfortable"
              :disabled="saving"
              @click="confirming = row"
            />
            <v-btn
              :aria-label="$t('actions.moveUp')"
              :title="$t('actions.moveUp')"
              icon="mdi-arrow-up"
              variant="text"
              size="small"
              density="comfortable"
              :disabled="saving || index == 0"
              @click="move(index, index - 1)"
            />
            <v-btn
              :aria-label="$t('actions.moveDown')"
              :title="$t('actions.moveDown')"
              icon="mdi-arrow-down"
              variant="text"
              size="small"
              density="comfortable"
              :disabled="saving || index == shown.length - 1"
              @click="move(index, index + 1)"
            />
          </div>
        </td>
      </tr>
    </tbody>
    <tbody v-if="shown.length == 0">
      <tr>
        <td
          :colspan="smAndDown ? 5 : 7"
          class="text-center"
        >
          {{ $t('noData') }}
        </td>
      </tr>
    </tbody>
  </v-table>
  <v-dialog
    :model-value="!!confirming"
    width="320"
    class="delete-confirm"
    :aria-label="$t('actions.del')"
    @update:model-value="open => { if (!open) confirming = null }"
  >
    <v-card :title="$t('actions.del')">
      <v-divider />
      <v-card-text>
        <bdi v-if="confirming">{{ confirming.name || result(confirming) }}</bdi>
        <div>{{ $t('confirm') }}</div>
      </v-card-text>
      <v-card-actions>
        <v-btn
          color="error"
          variant="outlined"
          :disabled="saving"
          @click="del"
        >
          {{ $t('yes') }}
        </v-btn>
        <v-btn
          variant="outlined"
          @click="confirming = null"
        >
          {{ $t('no') }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
// The route rules or the DNS rules, in the order they are tried in. Every
// change is saved at once.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useDisplay } from 'vuetify'
import Sortable from 'sortablejs'
import Data from '@/store/modules/data'
import RuleConditions from '@/components/RuleConditions.vue'
import type { RuleRow } from '@/types/rules'

type Row = RuleRow<object>

const props = defineProps<{
  // what the rules are saved as
  object: 'rules' | 'dnsrules'
  rows: Row[]
  // the options of a rule that belong to its action
  actionKeys: string[]
  // useSaving of the page, which has other forms that save rules
  saving: boolean
  once: (send: () => Promise<boolean>) => Promise<boolean>
}>()
const emit = defineEmits<{ edit: [id: number] }>()

const { smAndDown } = useDisplay()

// The rows as they were when a drag began, or in the order that is being saved.
// A poll may bring other rows meanwhile, and the table must not change under
// the pointer.
const held = ref<Row[] | null>(null)
const shown = computed((): Row[] => held.value ?? props.rows)

const result = (row: Row): string => {
  const rule = row.rule as { action?: string, outbound?: string, server?: string }
  const target = rule.outbound ?? rule.server
  return (rule.action ?? 'route') + (target ? ' → ' + target : '')
}

// A rule that is off keeps its place in the list, and the core is not given it.
const toggle = async (row: Row, enable: boolean) => {
  if ((row.enable !== false) === enable) return
  await props.once(() => Data().save(props.object, 'edit', { ...row, enable }))
}

// A poll can replace a row while the dialog is open. Keep the stamp that was reviewed.
const confirming = ref<Row | null>(null)
const del = async () => {
  const row = confirming.value
  if (!row || props.saving) return
  confirming.value = null
  await props.once(() => Data().save(props.object, 'del', { id: row.id, stamp: row.stamp }))
}

// A new order is saved at once, with the one it was made from: the server
// refuses it when that is not the order it holds any more. The next move waits
// for the answer, since it has to start from the new order.
const move = async (from: number, to: number) => {
  const before = shown.value
  if (props.saving || from == to || !before[from] || !before[to]) {
    held.value = null
    return
  }
  const after = [...before]
  after.splice(to, 0, ...after.splice(from, 1))
  held.value = after
  try {
    await props.once(() => Data().save(props.object, 'sort', { ids: after.map(r => r.id), from: before.map(r => r.id) }))
  } finally {
    held.value = null
  }
}

const body = ref<HTMLElement | null>(null)
let sortable: Sortable | undefined
let next: Node | null = null
onMounted(() => {
  if (!body.value) return
  sortable = Sortable.create(body.value, {
    // Only by the handle: on a phone a touch anywhere else scrolls the page.
    handle: '.rule-handle',
    draggable: 'tr',
    direction: 'vertical',
    animation: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 150,
    // The drag and drop of the browser does not start from a touch, and this
    // is the same with a mouse as with a finger.
    forceFallback: true,
    disabled: props.saving,
    onChoose: ({ item }) => { next = item.nextSibling },
    onStart: () => { held.value = shown.value },
    onEnd: ({ item, from, oldDraggableIndex, newDraggableIndex }) => {
      // The row goes back to where Vue put it, and Vue moves it.
      if (next === null || next.parentNode === from) from.insertBefore(item, next)
      next = null
      if (oldDraggableIndex == null || newDraggableIndex == null) {
        held.value = null
        return
      }
      void move(oldDraggableIndex, newDraggableIndex)
    },
  })
})
watch(() => props.saving, (saving) => sortable?.option('disabled', saving))
onBeforeUnmount(() => sortable?.destroy())
</script>

<style scoped>
.rule-table.v-table {
  border-radius: 16px;
  border: 1px solid var(--edge);
  background: var(--glass);
}
.rule-table :deep(.v-table__wrapper) { border-radius: inherit; }
.rule-table :deep(th) { background: rgba(var(--v-theme-on-surface), .045); }
.rule-name > bdi { font-weight: 600; }
.rule-table bdi, .delete-confirm bdi, .rule-result { overflow-wrap: anywhere; }
.rule-table .narrow { white-space: nowrap; }
@media (min-width: 600px) {
  .rule-table .narrow { width: 1px; }
}
/* the switch gives its cell no width of its own */
.rule-switch {
  min-width: 62px;
}
/* or it is on the wrong side of a right-to-left page */
.rule-result {
  width: fit-content;
}
.rule-table td {
  padding-block: 4px !important;
}
.rule-table :deep(.v-selection-control) {
  min-height: 0;
}
.rule-name,
.rule-conditions {
  overflow-wrap: anywhere;
}
.rule-disabled > td:not(.narrow) {
  color: var(--quiet);
}
.rule-handle {
  width: 32px;
  height: 40px;
  color: var(--quiet);
  cursor: grab;
  /* or the touch scrolls the page */
  touch-action: none;
}
.rule-actions {
  display: flex;
}
@media (max-width: 599px) {
  .rule-table :deep(thead) { display: none; }
  .rule-table :deep(table), .rule-table tbody { display: block; }
  .rule-table tbody tr {
    display: grid;
    grid-template-columns: auto auto minmax(0, 1fr) auto;
    align-items: center;
    padding: 6px;
  }
  .rule-table tbody tr + tr { border-top: 1px solid var(--edge); }
  .rule-table tbody tr td {
    border: 0 !important;
    padding-inline: 4px !important;
    height: auto !important;
    width: auto;
  }
  .rule-switch { grid-column: 4; grid-row: 1; }
  .rule-name { grid-column: 3; grid-row: 1; }
  .action-cell, .rule-table td[colspan] { grid-column: 1 / -1; }
  .rule-actions { justify-content: flex-end; gap: 6px; }
  .rule-actions .v-btn { width: 40px; height: 40px; }
}
/* The row itself moves through the table. Its copy under the pointer is out of
   the table and without the widths of its columns. */
.sortable-fallback {
  opacity: 0 !important;
}
.sortable-ghost {
  background: rgba(var(--v-theme-primary), 0.15);
}
</style>
