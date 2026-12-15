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
      <template
        v-for="group in groups"
        :key="group.title"
      >
        <button
          class="nav-section"
          :aria-expanded="!closed.includes(group.title)"
          @click="toggle(group.title)"
        >
          {{ $t('release.'+group.title) }}
          <v-icon
            size="16"
            :icon="closed.includes(group.title)?'mdi-chevron-down':'mdi-chevron-up'"
          />
        </button>
        <template v-if="!closed.includes(group.title)">
          <v-list-item
            v-for="item in group.items"
            :key="item.path"
            link
            :to="item.path"
            :active="router.currentRoute.value.fullPath === item.path"
          >
            <template #prepend>
              <v-icon :icon="item.icon" />
            </template>
            <v-list-item-title>{{ item.title==='xS-Pay'?item.title:$t(item.title) }}</v-list-item-title>
          </v-list-item>
        </template>
      </template>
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


import {ref} from 'vue'
const closed=ref((localStorage.getItem('navGroups')||'').split(',').filter(Boolean))
function toggle(id:string){
 closed.value=closed.value.includes(id)?closed.value.filter(v=>v!==id):[...closed.value,id]
 localStorage.setItem('navGroups',closed.value.join(','))
}
const groups=[
 {title:'overview',items:[
{ title: 'pages.home', icon: 'mdi-home',  path: '/' },
{ title: 'pages.pulse', icon: 'mdi-pulse', path: '/pulse' },
 ]},
 {title:'proxy',items:[
{ title: 'pages.inbounds', icon: 'mdi-cloud-download',  path: '/inbounds' },
{ title: 'pages.clients', icon: 'mdi-account-multiple',  path: '/clients' },
{ title: 'pages.outbounds', icon: 'mdi-cloud-upload',  path: '/outbounds' },
{ title: 'pages.endpoints', icon: 'mdi-cloud-tags',  path: '/endpoints' },
{ title: 'pages.services', icon: 'mdi-server',  path: '/services' },
 ]},
 {title:'routing',items:[
{ title: 'pages.basics', icon: 'mdi-application-cog',  path: '/basics' },
{ title: 'pages.rules', icon: 'mdi-routes',  path: '/rules' },
{ title: 'pages.dns', icon: 'mdi-dns',  path: '/dns' },
{title:'rule.ruleset',icon:'mdi-earth',path:'/rules?section=sets'}
 ]},
 {title:'commerce',items:[
{title:'xS-Pay',icon:'mdi-wallet',path:'/settings?section=payments'},
{title:'release.plans',icon:'mdi-tag-multiple',path:'/settings?section=offers'},
{title:'release.invoices',icon:'mdi-receipt',path:'/settings?section=invoices'}
 ]},
 {title:'management',items:[
{ title: 'pages.admins', icon: 'mdi-account-tie',  path: '/admins' },
{ title: 'pages.tls', icon: 'mdi-certificate',  path: '/tls' },
{title:'main.backup.title',icon:'mdi-backup-restore',path:'/?section=backup'},
{title:'release.appCenter',icon:'mdi-apps',path:'/settings?section=apps'},
{ title: 'pages.settings', icon: 'mdi-cog',  path: '/settings' },
 ]},
]
const Logout = async () => {
  logout()
}
</script>
<style scoped>
.nav-section{width:100%;display:flex;align-items:center;justify-content:space-between;padding:.9rem .75rem .35rem;font-weight:650;font-size:.73rem;letter-spacing:.065em;text-transform:uppercase;opacity:.74}
.v-list-item-title{white-space:normal;overflow-wrap:anywhere}
</style>
