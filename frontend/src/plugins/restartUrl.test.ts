import { describe, expect, it } from 'vitest'
import { restartURL } from './restartUrl'

const before = { webURI: '', webDomain: '', webPort: '2095', webPath: '/app/', webCertFile: '', webKeyFile: '' }
const current = 'https://old.example/app/settings'

describe('panel restart navigation', () => {
  it('keeps the reverse proxy scheme and public port for domain-only changes', () => {
    expect(restartURL({ ...before, webDomain: 'new.example' }, before, current)).toBe('https://new.example/app/settings')
  })
  it('honors an explicit public URI', () => {
    expect(restartURL({ ...before, webURI: 'https://public.example/panel/' }, before, current)).toBe('https://public.example/panel/')
  })
  it('handles a new IPv6 host, listener port and base path together', () => {
    expect(restartURL({ ...before, webDomain: '::1', webPath: '/control/', webPort: '8443' }, before, current)).toBe('https://[::1]:8443/control/settings')
  })
})
