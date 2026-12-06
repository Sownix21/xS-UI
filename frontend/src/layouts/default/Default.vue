<template>
  <v-app class="panel-shell">
    <button
      v-if="!isMobile && !displayDrawer"
      class="navigation-edge"
      :aria-label="$t('a11y.menu')"
      @mouseenter="displayDrawer = true"
      @click="displayDrawer = true"
    />
    <drawer
      :is-mobile="isMobile"
      :display-drawer="displayDrawer"
      @mouseleave="!isMobile && (displayDrawer = false)"
      @keydown.esc="displayDrawer = false"
      @toggle-drawer="toggleDrawer"
    />
    <default-bar
      @toggle-drawer="toggleDrawer"
    />
    <default-view />
    <update-modal v-model="updateVisible" />
  </v-app>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue'
import DefaultBar from './AppBar.vue'
import Drawer from './Drawer.vue'
import DefaultView from './View.vue'
import { useDisplay } from 'vuetify'
import Data from '@/store/modules/data'
import UpdateModal from '@/layouts/modals/Update.vue'
import { storeToRefs } from 'pinia'

const { smAndDown } = useDisplay()
const displayDrawer = ref(false)

const toggleDrawer = () => {
  displayDrawer.value = !displayDrawer.value
}

const isMobile = computed((): boolean => smAndDown.value)

// Reset the overlay when crossing the mobile breakpoint.
watch(smAndDown, () => { displayDrawer.value = false })

const { updateVisible } = storeToRefs(Data())

onMounted(() => { Data().checkUpdate() })
</script>

<style scoped>
.navigation-edge { position:fixed; inset-block:0; inset-inline-start:0; width:8px; z-index:1008; appearance:none; background:transparent; border:0; padding:0; }
.navigation-edge:focus-visible { outline:2px solid currentColor; }
</style>
