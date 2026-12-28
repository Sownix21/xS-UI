import { describe, expect, it } from 'vitest'
import { dnsPresets, presetServer, presetTag, presetTypes } from './dnsPresets'

const find = (id: string) => dnsPresets.find(p => p.id === id)!

describe('DNS server presets', () => {
  it('creates independent typed server objects with no UI metadata', () => {
    const ports: Record<string,number> = { https: 443, tls: 853, quic: 853, udp: 53, tcp: 53 }
    expect(new Set(dnsPresets.map(p => p.id)).size).toBe(dnsPresets.length)
    for (const p of dnsPresets) {
      for (const type of presetTypes(p)) {
        const s = presetServer(p, type, 'custom')
        expect(s).toEqual({
          type, tag: 'custom', server: p.address, server_port: ports[type],
          ...(['https', 'tls', 'quic'].includes(type)
            ? { tls: { enabled: true, server_name: type === 'https' ? p.https ?? p.tls : p.tls } } : {}),
          ...(type === 'https' ? { path: p.path ?? '/dns-query', headers: {} } : {}),
        })
        if (s.tls) {
          s.tls.insecure = true
          expect(presetServer(p, type, 'test').tls.insecure).toBeUndefined()
        }
      }
    }
  })

  it('uses the correct transport-specific authorities and paths', () => {
    const server = (id: string, type: string) => presetServer(find(id), type, 'test')
    expect(server('cloudflare', 'tls').tls.server_name).toBe('one.one.one.one')
    expect(server('cloudflare', 'https').tls.server_name).toBe('cloudflare-dns.com')
    expect(server('hagezi-proplus', 'https')).toMatchObject({
      server: '76.76.2.42', tls: { server_name: 'freedns.controld.com' }, path: '/x-hagezi-proplus',
    })
    expect(server('hagezi-proplus', 'quic').tls.server_name).toBe('x-hagezi-proplus.freedns.controld.com')
    expect(server('adguard', 'local')).toMatchObject({ type: 'https', server: '94.140.14.14', path: '/dns-query' })
    expect(server('google', 'quic').type).toBe('https')
    expect(server('quad9', 'udp')).toEqual({ type: 'udp', server: '9.9.9.9', server_port: 53, tag: 'test' })
  })

  it('generates non-conflicting tags without renaming existing entries', () => {
    expect(presetTag('quad9', 'tls', ['dns-quad9-tls', 'dns-quad9-tls-2'])).toBe('dns-quad9-tls-3')
  })
})
