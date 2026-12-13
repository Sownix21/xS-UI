import { expect, it } from 'vitest'
import { editSelection, orderSelectors, selection } from './subscriptionOrder'

it('prioritizes domain sets even when direct was configured first', () => {
  const rules = editSelection(editSelection([], 'direct', ['geosite-cn','geoip-cn']), 'proxy', ['geosite-google-play','geoip-google'])
  expect(rules.map(r => r.rule_set)).toEqual([['geosite-cn'],['geosite-google-play'],['geoip-cn'],['geoip-google']])
  expect(selection(rules,'direct')).toEqual(['geosite-cn','geoip-cn'])
  expect(orderSelectors(rules)).toEqual(rules)
  expect(editSelection(rules,'direct',[])).toHaveLength(2)
})
it('retains user conditions and their precedence', () => {
  const custom = { action:'reject', protocol:'dns', rule_set:['geoip-cn'] }
  const rules = editSelection([custom], 'block', ['geosite-ads'])
  expect(rules[0]).toBe(custom)
  expect(selection(rules,'block')).toEqual(['geosite-ads'])
})
