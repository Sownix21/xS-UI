<template>
  <v-overlay
    :model-value="loading"
    persistent
    content-class="text-center"
    class="align-center justify-center"
  >
    <v-progress-circular
      indeterminate
      size="64"
    />
    <br>
    {{ $t('loading') }}
  </v-overlay>
  <LiquidMaterial v-if="appearance === 'liquid'" />
  <Message />
  <PanelHelp />
  <router-view />
</template>

<script lang="ts" setup>
import { defineAsyncComponent, inject, ref, type Ref } from 'vue'
import { appearance } from '@/components/liquid/appearance'
import PanelHelp from '@/components/PanelHelp.vue'
import Message from '@/components/message.vue'
const LiquidMaterial = defineAsyncComponent(() => import('@/components/liquid/LiquidMaterial.vue'))

const loading:Ref = inject('loading')?? ref(false)

// Change page title
document.title = "xS-UI " + document.location.hostname
</script>

<style>
/* Let translated options inherit the active locale. Technical values keep
   a stable reading order without forcing selection labels into LTR. */
.v-field__input:is(input, textarea):not([dir]) {
  unicode-bidi: plaintext;
}
.v-field__input:is(input[type=url],input[type=email],input[type=number],input[type=tel]) {
  direction: ltr;
}

/* All fields of the row are switched off in the options menu. */
.v-row:empty {
  display: none;
}
</style>