<template>
  <v-app class="login-shell">
    <main class="login-stage">
      <v-card class="login-card">
        <div
          class="login-art"
          aria-hidden="true"
        >
          <span class="orbital" />
        </div>
        <div class="login-brand">
          <img
            src="@/assets/logo.svg"
            width="40"
            height="40"
            alt=""
          >xS-UI
        </div>
        <h1>{{ $t('login.title') }}</h1>
        <v-card-text>
          <v-form
            ref="form"
            @submit.prevent="login"
          >
            <v-text-field
              v-model="username"
              autocomplete="username"
              prepend-inner-icon="mdi-account-outline"
              :label="$t('login.username')"
              :rules="usernameRules"
              required
            />
            <v-text-field
              v-model="password"
              autocomplete="current-password"
              prepend-inner-icon="mdi-lock-outline"
              :label="$t('login.password')"
              :rules="passwordRules"
              type="password"
              required
            />
            <v-text-field
              v-model="otp"
              label="Authenticator or recovery code (if enabled)"
              autocomplete="one-time-code"
            />
            <v-btn
              :loading="loading"
              type="submit"
              color="primary"
              block
              class="mt-2"
            >
              {{ $t('actions.submit') }}
            </v-btn>
          </v-form>
          <v-select
            v-model="$i18n.locale"
            density="compact"
            class="mt-2"
            hide-details
            variant="outlined"
            :items="languages"
            @update:model-value="changeLocale"
          >
            <template #append>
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
            </template>
          </v-select>
        </v-card-text>
      </v-card>
    </main>
  </v-app>
</template>

<script lang="ts" setup>
import { ref } from "vue"
import { useLocale } from 'vuetify'
import { i18n, languages } from '@/locales'
import { useRouter } from 'vue-router'
import HttpUtil from '@/plugins/httputil'
import { setAuthenticated } from '@/plugins/auth'
import { useThemeSwitcher } from '@/composables/useThemeSwitcher'


const locale = useLocale()
const { themes, changeTheme, isActiveTheme } = useThemeSwitcher()

const username = ref('')
const usernameRules = [
  (value: string) => {
    if (value?.length > 0) return true
    return i18n.global.t('login.unRules')
  },
]

const otp = ref('')
const password = ref('')
const passwordRules = [
  (value: string) => {
    if (value?.length > 0) return true
    return i18n.global.t('login.pwRules')
  },
]

const loading = ref(false)
const router = useRouter()

const login = async () => {
  if (username.value == '' || password.value == '') return
  loading.value=true
  const response = await HttpUtil.post('api/login',{user: username.value, pass: password.value, otp: otp.value})
  if(response.success){
    setAuthenticated()
    await router.replace('/')
  } else {
    loading.value=false
  }
}
const changeLocale = (l: string | null) => {
  locale.current.value = l ?? 'en'
  localStorage.setItem('locale', locale.current.value)
}
</script>
