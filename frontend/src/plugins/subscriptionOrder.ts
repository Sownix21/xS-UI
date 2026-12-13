type Rule = { rule_set?: string[], action?: string, outbound?: string }
type Category = 'proxy' | 'direct' | 'block'

// Only edit the simple rules produced by the three subscription selectors.
// Extra conditions, custom actions and logical rules are user-authored.
function category(r: Rule): Category | undefined {
  if (!Array.isArray(r?.rule_set) || !r.rule_set.every(t => typeof t === 'string')) return
  const keys = Object.keys(r)
  if (r.action === 'reject' && keys.length === 2) return 'block'
  if (r.action === 'route' && keys.length === 3 && (r.outbound === 'proxy' || r.outbound === 'direct')) return r.outbound
}

export function selection(rules: Rule[] = [], target: Category) {
  return [...new Set(rules.flatMap(r => category(r) === target ? r.rule_set ?? [] : []))]
}

export function orderSelectors(rules: Rule[]) {
  const result: Rule[] = []
  const ip: Rule[] = []
  for (const r of rules) {
    if (!category(r)) {
      result.push(...ip.splice(0), r)
      continue
    }
    const addresses = r.rule_set!.filter(t => t.startsWith('geoip-'))
    const domains = r.rule_set!.filter(t => !t.startsWith('geoip-'))
    if (domains.length) result.push({ ...r, rule_set: domains })
    if (addresses.length) ip.push({ ...r, rule_set: addresses })
  }
  return result.concat(ip)
}

export function editSelection(rules: Rule[] = [], target: Category, tags: string[]) {
  const index = rules.findIndex(r => category(r) === target)
  const next = rules.filter(r => category(r) !== target)
  if (tags.length) {
    const rule = target === 'block' ? { action: 'reject' } : { action: 'route', outbound: target }
    next.splice(index < 0 ? next.length : index, 0, { ...rule, rule_set: [...new Set(tags)] })
  }
  return orderSelectors(next)
}
