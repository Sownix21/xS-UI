<template>
  <v-defaults-provider :defaults="defaults">
    <slot />
  </v-defaults-provider>
</template>

<script setup lang="ts">
const field = { density: 'compact', variant: 'filled', hideDetails: 'auto' }
const defaults = {
  VTextField: field, VSelect: field, VCombobox: field, VTextarea: field,
  VSwitch: { density: 'compact', hideDetails: 'auto', color: 'primary' },
}
</script>
