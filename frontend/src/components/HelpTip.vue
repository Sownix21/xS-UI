<template>
  <v-tooltip
    location="top"
    :max-width="320"
    :open-delay="180"
    open-on-click
    open-on-focus
    :text="text"
    content-class="option-tooltip"
  >
    <template #activator="{ props }">
      <button
        v-bind="props"
        type="button"
        class="option-help"
        :aria-label="text"
        @click.stop
      >
        <v-icon
          icon="mdi-help-circle-outline"
          size="17"
        />
      </button>
    </template>
  </v-tooltip>
</template>

<script setup lang="ts">
defineProps<{text: string}>()
</script>
