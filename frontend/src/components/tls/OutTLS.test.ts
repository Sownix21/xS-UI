import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { i18n } from '@/locales'
import OutTLS from './OutTLS.vue'

describe('TLS settings for a stored DNS server', () => {
  it('opens without adding missing TLS settings and writes to the original server on enable', async () => {
    const server = reactive({ type: 'https', server: 'dns.example.org' })
    const wrapper = mount(OutTLS, {
      props: { outbound: server },
      global: { plugins: [createVuetify({ components, directives }), i18n] },
    })
    expect(server).not.toHaveProperty('tls')
    expect(wrapper.vm.tlsEnable).toBe(false)
    await wrapper.get('input[type="checkbox"]').setValue(true)
    expect(server).toHaveProperty('tls.enabled', true)
    wrapper.unmount()
  })
})
