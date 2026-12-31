import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { reactive, nextTick } from 'vue'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { i18n } from '@/locales'
import Transport from '../Transport.vue'
import XHttp from './XHttp.vue'
import HelpTip from '../HelpTip.vue'
import type { XHTTP } from '@/types/transport'

describe('XHTTP editor', () => {
  for (const inbound of [true, false]) {
    it('keeps XHTTP settings on the ' + (inbound ? 'inbound' : 'outbound'), async () => {
      const data = reactive<{transport: XHTTP}>({ transport: { type: 'ws', path: '/old' } })
      const wrapper = mount(Transport, {
        props: { data, inbound },
        global: { components: { HelpTip }, plugins: [createVuetify({ components, directives }), i18n] },
      })
      try {
        wrapper.vm.transportType = 'xhttp'
        await nextTick()
        expect(data.transport).toEqual({ type: 'xhttp', mode: 'auto', path: '/' })
        const form = wrapper.getComponent(XHttp)
        const proxy = form.findComponent(components.VCombobox)
        expect(proxy.exists()).toBe(inbound)
        form.getComponent(components.VSelect).vm.$emit('update:modelValue', 'packet-up')
        await nextTick()
        expect(data.transport.mode).toBe('packet-up')
        if (inbound) {
          data.transport.trusted_proxies = ['192.0.2.1/32']
          data.transport.client_ip_header = 'X-Real-IP'
          await nextTick()
          proxy.vm.$emit('update:modelValue', [])
          await nextTick()
          expect(data.transport.client_ip_header).toBeUndefined()
        }
        wrapper.vm.transportType = 'grpc'
        await nextTick()
        expect(data.transport).toEqual({ type: 'grpc' })
      } finally {
        wrapper.unmount()
      }
    })
  }
})
