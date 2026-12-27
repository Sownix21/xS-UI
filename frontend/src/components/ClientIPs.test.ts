import { describe, it, expect, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { i18n } from '@/locales'
import HttpUtils from '@/plugins/httputil'
import ClientIPs from './ClientIPs.vue'

vi.mock('@/plugins/httputil', () => ({ default: { get: vi.fn() } }))

describe('client IP menu', () => {
  it('only loads while visible, drops stale responses and stops polling on close', async () => {
    vi.useFakeTimers()
    const first = Promise.withResolvers<Awaited<ReturnType<typeof HttpUtils.get>>>()
    const get = vi.mocked(HttpUtils.get)
    get.mockReturnValueOnce(first.promise).mockResolvedValue({
      success: true, msg: '', obj: {
        slots: 1, active: ['2001:db8::1', '2001:db8::2'], refused: [{ ip: '192.0.2.3', at: 123 }]
      }
    })
    const wrapper = mount(ClientIPs, {
      props: { name: 'one', label: 'IPs', lit: true, limit: 2 },
      global: {
        plugins: [i18n],
        stubs: {
          VMenu: { name: 'VMenu', props: ['modelValue'], template: '<div><slot name="activator" :props="{}" /><slot v-if="modelValue" /></div>' },
          VCard: { template: '<section><slot /></section>' }
        }
      }
    })
    try {
      expect(get).not.toHaveBeenCalled()
      const menu = wrapper.findComponent({ name: 'VMenu' })
      menu.vm.$emit('update:modelValue', true)
      await flushPromises()
      expect(get.mock.calls[0][1]).toEqual({ user: 'one' })
      await wrapper.setProps({ name: 'two' })
      await flushPromises()
      expect(get.mock.calls[1][1]).toEqual({ user: 'two' })
      expect(get.mock.calls[0][2]).toMatchObject({ signal: { aborted: true } })
      first.resolve({ success: false, msg: '', obj: null })
      await flushPromises()
      expect(wrapper.text()).toContain('2001:db8::2')
      expect(wrapper.text()).toContain('192.0.2.3')
      expect(wrapper.text()).toContain('1 / 2')
      await vi.advanceTimersByTimeAsync(5000)
      expect(get).toHaveBeenCalledTimes(3)
      menu.vm.$emit('update:modelValue', false)
      await flushPromises()
      await vi.advanceTimersByTimeAsync(10000)
      expect(get).toHaveBeenCalledTimes(3)
    } finally {
      wrapper.unmount()
      vi.useRealTimers()
    }
  })
})
