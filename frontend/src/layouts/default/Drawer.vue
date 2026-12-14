<template>
  <v-navigation-drawer
    :model-value="displayDrawer"
    temporary
    :scrim="isMobile"
    :width="212"
    @update:model-value="value => { if (value !== displayDrawer) $emit('toggleDrawer') }"
  >
    <div class="drawer-brand">
      <img
        src="@/assets/logo.svg"
        alt=""
        width="36"
        height="36"
      >
      <span>xS-UI</span>
      <v-btn
        v-if="isMobile"
        :aria-label="$t('actions.close')"
        icon="mdi-close"
        variant="text"
        @click="$emit('toggleDrawer')"
      />
    </div>

    <v-divider />

    <v-list
      density="compact"
      nav
    >
      <v-list-item
        v-for="(item, index) in menu"
        :key="item.title"
        :class="{ 'nav-break': index === 3 || index === 10 }"
        link
        :to="item.path"
        :active="router.currentRoute.value.path == item.path"
      >
        <template #prepend>
          <v-icon :icon="item.icon" />
        </template>
        <v-list-item-title>{{ $t(item.title) }}</v-list-item-title>
      </v-list-item>
    </v-list>
    <template #append>
      <v-list-item
        prepend-icon="mdi-logout"
        :title="$t('menu.logout')"
        @click="Logout"
      />
    </template>
  </v-navigation-drawer>
</template>

<script lang="ts" setup>
import router from '@/router'
import { logout } from '@/plugins/httputil'

defineProps<{ isMobile: boolean, displayDrawer: boolean }>()
defineEmits<{ toggleDrawer: [] }>()


const menu = [
  { title: 'pages.home', icon: 'mdi-home',  path: '/' },
  { title: 'pages.pulse', icon: 'mdi-pulse', path: '/pulse' },
  { title: 'pages.inbounds', icon: 'mdi-cloud-download',  path: '/inbounds' },
  { title: 'pages.clients', icon: 'mdi-account-multiple',  path: '/clients' },
  { title: 'pages.outbounds', icon: 'mdi-cloud-upload',  path: '/outbounds' },
  { title: 'pages.endpoints', icon: 'mdi-cloud-tags',  path: '/endpoints' },
  { title: 'pages.services', icon: 'mdi-server',  path: '/services' },
  { title: 'pages.tls', icon: 'mdi-certificate',  path: '/tls' },
  { title: 'pages.basics', icon: 'mdi-application-cog',  path: '/basics' },
  { title: 'pages.rules', icon: 'mdi-routes',  path: '/rules' },
  { title: 'pages.dns', icon: 'mdi-dns',  path: '/dns' },
  { title: 'pages.admins', icon: 'mdi-account-tie',  path: '/admins' },
  { title: 'pages.settings', icon: 'mdi-cog',  path: '/settings' },
]

const Logout = async () => {
  logout()
}
</script>