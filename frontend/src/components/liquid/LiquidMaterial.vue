<template>
  <img
    id="liquid-wall"
    ref="wall"
    :src="dark ? night : day"
    data-glisse-backdrop=""
    alt=""
    aria-hidden="true"
  >
</template>
<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watchEffect } from 'vue'
import { useTheme } from 'vuetify'
import { mountMaterial } from '../../../../sub/material/material.js'
import day from '../../../../sub/material/day.webp'
import night from '../../../../sub/material/night.webp'
import './liquid.css'
const theme = useTheme()
const dark = computed(() => theme.current.value.dark)
const wall = ref<HTMLImageElement>()
const root = document.documentElement
let dispose: (() => void) | undefined
watchEffect(() => {
  root.dataset.panelAppearance = 'liquid'
  root.classList.toggle('liquid-dark', dark.value)
})
onMounted(() => {
  if (wall.value && 'IntersectionObserver' in window)
    dispose = mountMaterial(document, wall.value, '.v-navigation-drawer--active,.panel-bar,.server-banner,.workspace-surface,.login-card,.v-dialog .v-overlay__content > .v-card')
})
onBeforeUnmount(() => {
  dispose?.()
  delete root.dataset.panelAppearance
  root.classList.remove('liquid-dark')
})
</script>
