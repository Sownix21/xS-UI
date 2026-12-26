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
.v-overlay .v-list-item,
.v-field__input {
  direction: ltr;
}
</style>