import './accent'
/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Styles
import '@mdi/font/css/materialdesignicons.css'
import 'vuetify/styles/main.css'

import { fa, en, vi, zhHans, zhHant, ru } from 'vuetify/locale'

// Composables
import { createVuetify } from 'vuetify'

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  defaults: {
    VBtn: { rounded: 'pill', elevation: 0 },
    VCard: { rounded: 'xl', elevation: 0 },
    VRow: { density: 'compact' },
    VTextField: {
      variant: 'outlined',
    },
    VSelect: {
      variant: 'outlined',
    },
    VCombobox: {
      variant: 'outlined',
    },
    VTextarea: {
      variant: 'outlined',
    },
  },
  theme: {
    defaultTheme: localStorage.getItem('theme') ?? 'system',
    themes: {
      light: {
        colors: {
          primary: '#00685c', secondary: '#80502b', background: '#edf2ee', surface: '#fcfdf9',
          'on-surface': '#152923', info: '#28618a', success: '#32704a', error: '#a8323b',
        },
      },
      dark: {
        colors: {
          primary: '#83dfbe', secondary: '#f3b483', background: '#101916', surface: '#1e2b26',
          'on-surface': '#e5eee8', info: '#94c9ed', success: '#98d5a3', error: '#ffabb0',
        },
      },
    },
  },
  locale: {
    locale: localStorage.getItem("locale") ?? 'en',
    fallback: 'en',
    messages: { en, fa, vi, zhHans, zhHant, ru },
  },
})
