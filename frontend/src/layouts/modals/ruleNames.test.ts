import { describe, expect, it } from 'vitest'
import { shallowMount } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import { i18n } from '@/locales'
import Rule from './Rule.vue'
import DnsRule from './DnsRule.vue'

const vuetify = createVuetify({ components })

for (const Editor of [Rule, DnsRule]) {
  describe(Editor === Rule ? 'Routing rule name' : 'DNS rule name', () => {
    for (const original of [
      { type: 'default', action: 'reject', domain: ['example.org'], method: 'drop' },
      { type: 'logical', mode: 'and', action: 'reject', rules: [{ domain: 'example.org' }] },
    ]) {
      it('preserves the original ' + original.type + ' rule on rename and clear', async () => {
        const wrapper = shallowMount(Editor, {
          props: {
            visible: false, index: 0, data: JSON.stringify({ ...original, _xsName: 'First' }),
            clients: [], inTags: [], outTags: [], rsTags: [], serverTags: [], ruleSets: [],
          },
          global: { plugins: [vuetify, i18n] },
        })
        await wrapper.setProps({ visible: true })
        expect(wrapper.vm.ruleName).toBe('First')
        await wrapper.setData({ ruleName: '  Office  ' })
        wrapper.vm.saveChanges()
        expect(wrapper.emitted('save')?.[0]).toEqual([{ ...original, _xsName: 'Office' }])
        await wrapper.setData({ ruleName: null })
        wrapper.vm.saveChanges()
        expect(wrapper.emitted('save')?.[1]).toEqual([original])
        await wrapper.setProps({ visible: false })
        await wrapper.setProps({ visible: true, index: -1, data: '' })
        expect(wrapper.vm.ruleName).toBe('')
        wrapper.unmount()
      })
    }
  })
}
