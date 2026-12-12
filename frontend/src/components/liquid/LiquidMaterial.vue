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
import { mountTabLenses } from './tabLens'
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
  if (!wall.value || !('IntersectionObserver' in window) || !('ResizeObserver' in window)) return
  const fixed = '.v-navigation-drawer--active,.panel-bar,.login-card,.v-dialog .v-overlay__content > .v-card'
  const selector = matchMedia('(pointer: coarse)').matches ? fixed : fixed + ',.server-banner'
  const material = mountMaterial(document, wall.value, selector)
  const tabs = mountTabLenses(wall.value)
  dispose = () => {
    tabs()
    material()
  }
})
onBeforeUnmount(() => {
  dispose?.()
  delete root.dataset.panelAppearance
  root.classList.remove('liquid-dark')
})
</script>
