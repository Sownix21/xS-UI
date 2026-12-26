<template>
  <v-app-bar
    :elevation="0"
    class="panel-bar"
  >
    <v-btn
      variant="text"
      :aria-label="$t('a11y.menu')"
      icon="mdi-menu"
      @click="$emit('toggleDrawer')"
    />
    <v-app-bar-title class="bar-title">
      {{ $t(String(route.name)) }}
    </v-app-bar-title>
    <span
      class="bar-host"
      dir="ltr"
    ><v-icon
      icon="mdi-server-network-outline"
      size="16"
    />{{ hostname }}</span>
    <!-- A stopped core is invisible from the panel otherwise, and the flag
         survives a reboot, so it has to be said on every page. -->
    <v-chip
      v-if="maintenance"
      v-tooltip="$t('setting.maintenanceOnHint')"
      color="warning"
      variant="flat"
      density="comfortable"
      prepend-icon="mdi-wrench"
      class="mr-2"
    >
      {{ $t('setting.maintenance') }}
    </v-chip>
    <v-chip
      v-if="update"
      v-tooltip="$t('update.hint', { current: update.current })"
      color="info"
      variant="flat"
      density="comfortable"
      prepend-icon="mdi-update"
      class="mr-2"
      @click="Data().updateVisible = true"
    >
      {{ $t('update.available', { version: update.latest }) }}
    </v-chip>
    <v-btn
      data-guide-ui
      icon="mdi-help-circle-outline"
      :aria-label="helpText(i18nLocale, 'inspect')"
      :title="helpText(i18nLocale, 'inspect')"
      :aria-pressed="inspecting"
      aria-keyshortcuts="F1"
      @click="inspecting=!inspecting"
    />
    <v-menu location="bottom end">
      <template #activator="{ props }">
        <v-btn
          v-bind="props"
          icon="mdi-palette-outline"
          :aria-label="$t('theme.appearance')"
          :title="$t('theme.appearance')"
        />
      </template>
      <v-list :aria-label="$t('theme.appearance')">
        <v-list-item
          :active="appearance === 'classic'"
          :title="$t('theme.classic')"
          @click="setAppearance('classic')"
        />
        <v-list-item
          :active="appearance === 'liquid'"
          title="Liquid Glass"
          @click="setAppearance('liquid')"
        />
      </v-list>
    </v-menu>
    <v-menu>
      <template #activator="{ props }">
        <v-btn
          :aria-label="$t('a11y.language')"
          icon
          v-bind="props"
        >
          <v-icon>mdi-translate</v-icon>
        </v-btn>
      </template>
      <v-list>
        <v-list-item
          v-for="lang in languages"
          :key="lang.value"
          :active="isActiveLocale(lang.value)"
          @click="changeLocale(lang.value)"
        >
          <v-list-item-title>{{ lang.title }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-menu>
    <v-menu>
      <template #activator="{ props }">
        <v-btn
          :aria-label="$t('a11y.theme')"
          icon
          v-bind="props"
        >
          <v-icon>mdi-theme-light-dark</v-icon>
        </v-btn>
      </template>
      <v-list>
        <v-list-item
          v-for="th in themes"
          :key="th.value"
          :prepend-icon="th.icon"
          :active="isActiveTheme(th.value)"
          @click="changeTheme(th.value)"
        >
          <v-list-item-title>{{ $t(`theme.${th.value}`) }}</v-list-item-title>
        </v-list-item>
      </v-list>
    </v-menu>
  </v-app-bar>
</template>

<script lang="ts" setup>
import { inspecting } from '@/components/panelHelp'
import { helpText } from '@/locales/panelHelp'
import { appearance, setAppearance } from '@/components/liquid/appearance'
import { useLocale } from 'vuetify'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { languages } from '@/locales'
import { useThemeSwitcher } from '@/composables/useThemeSwitcher'
import { computed } from 'vue'
import Data from '@/store/modules/data'


defineEmits<{ toggleDrawer: [] }>()

const hostname = window.location.hostname
const route = useRoute()
const { locale: i18nLocale } = useI18n()
const vuetifyLocale = useLocale()
const { themes, changeTheme, isActiveTheme } = useThemeSwitcher()

const changeLocale = (l: string) => {
  i18nLocale.value = l
  vuetifyLocale.current.value = l
  localStorage.setItem('locale', l)
  window.location.reload()
}
const isActiveLocale = (l: string) => i18nLocale.value === l
const maintenance = computed((): boolean => Data().maintenance)
const update = computed(() => Data().update)
</script>
