import { createDnsServer } from '@/types/dns'

// Dial a public resolver IP directly. sing-box also uses the TLS server name
// for the HTTP authority, so encrypted presets need no bootstrap resolver.
interface Resolver {
  id: string
  title: string
  address: string
  tls: string
  https?: string
  path?: string
  quic?: boolean
}

function hagezi(profile: string, lastOctet: number): Resolver {
  const id = 'hagezi-' + profile.toLowerCase().replace(' ', '')
  return {
    id, title: 'HaGeZi ' + profile + ' · Control D',
    address: '76.76.2.' + lastOctet,
    tls: 'x-' + id + '.freedns.controld.com',
    https: 'freedns.controld.com', path: '/x-' + id, quic: true,
  }
}

export const dnsPresets: Resolver[] = [
  { id: 'adguard', title: 'AdGuard Public', address: '94.140.14.14', tls: 'dns.adguard-dns.com', quic: true },
  { id: 'adguard-family', title: 'AdGuard Family', address: '94.140.14.15', tls: 'family.adguard-dns.com', quic: true },
  { id: 'adguard-unfiltered', title: 'AdGuard Unfiltered', address: '94.140.14.140', tls: 'unfiltered.adguard-dns.com', quic: true },
  { id: 'cloudflare', title: 'Cloudflare', address: '1.1.1.1', tls: 'one.one.one.one', https: 'cloudflare-dns.com' },
  { id: 'cloudflare-security', title: 'Cloudflare Security', address: '1.1.1.2', tls: 'security.cloudflare-dns.com' },
  { id: 'cloudflare-family', title: 'Cloudflare Family', address: '1.1.1.3', tls: 'family.cloudflare-dns.com' },
  { id: 'google', title: 'Google Public DNS', address: '8.8.8.8', tls: 'dns.google' },
  { id: 'quad9', title: 'Quad9 Secure', address: '9.9.9.9', tls: 'dns.quad9.net' },
  { id: 'quad9-unfiltered', title: 'Quad9 Unfiltered', address: '9.9.9.10', tls: 'dns10.quad9.net' },
  hagezi('Light', 37),
  hagezi('Normal', 40),
  hagezi('Pro', 41),
  hagezi('Pro Plus', 42),
  hagezi('Ultimate', 45),
  hagezi('TIF', 46),
  { id: 'controld', title: 'Control D Unfiltered', address: '76.76.2.0', tls: 'p0.freedns.controld.com', https: 'freedns.controld.com', path: '/p0', quic: true },
]

export function presetTypes(preset: Resolver) {
  return preset.quic ? ['https', 'tls', 'quic', 'udp', 'tcp'] : ['https', 'tls', 'udp', 'tcp']
}

export function presetTag(id: string, type: string, existing: string[]) {
  const base = 'dns-' + id + '-' + type
  const used = new Set(existing)
  let tag = base
  for (let n = 2; used.has(tag); n++) tag = base + '-' + n
  return tag
}

export function presetServer(preset: Resolver, requested: string, tag: string) {
  const type = presetTypes(preset).includes(requested) ? requested : 'https'
  const server = createDnsServer(type, { tag, server: preset.address })
  if (type === 'https') server.path = preset.path ?? '/dns-query'
  if (server.tls) {
    server.tls = { enabled: true, server_name: type === 'https' ? preset.https ?? preset.tls : preset.tls }
  }
  return server
}
