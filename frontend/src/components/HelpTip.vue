<template>
  <v-tooltip
    location="top"
    max-width="min(25rem, calc(100vw - 32px))"
    max-height="min(22rem, 55dvh)"
    interactive
    :close-delay="180"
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
        :data-help-text="text"
        :aria-label="$t('release.helpLabel')"
        @click.stop.prevent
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
