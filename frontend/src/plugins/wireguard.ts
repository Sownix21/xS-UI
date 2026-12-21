function ipv4Prefix(value: string) {
  const match = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})(?:\/(\d{1,2}))?$/.exec(value.trim())
  if (!match) return
  const octets = match.slice(1, 5).map(Number)
  const bits = Number(match[5] ?? 32)
  if (bits > 32 || octets.some(octet => octet > 255)) return
  const ip = octets.reduce((address, octet) => address * 256 + octet, 0)
  const size = 2 ** (32 - bits)
  const start = Math.floor(ip / size) * size
  return { ip, size, start, end: start + size - 1 }
}

export function nextPeerAddress(addresses: string[] = [], peers: { allowed_ips?: string[] }[] = []) {
  const local = addresses.map(ipv4Prefix).filter(value => value !== undefined)
  const used = peers.flatMap(peer => peer.allowed_ips ?? []).map(ipv4Prefix)
    .filter(value => value !== undefined).map(({ start, end }) => [start, end])
  used.push(...local.map(({ ip }) => [ip, ip]))
  used.sort(([a], [b]) => a - b)
  for (const prefix of local) {
    // Host-only endpoints have no peer subnet. Retain the panel's default peer pool.
    const pool = prefix.size === 1 ? ipv4Prefix('10.0.1.0/24')! : prefix
    let address = pool.start + Number(pool.size > 2)
    for (const [start, end] of used) {
      if (start > address) break
      address = Math.max(address, end + 1)
    }
    if (address <= pool.end - Number(pool.size > 2)) {
      return [24, 16, 8, 0].map(shift => (address >>> shift) & 255).join('.') + '/32'
    }
  }
}

// Exact prefixes only. Broader routes, including full-tunnel defaults, are
// normal on a client. Use the browser's parser to normalize IPv6 spellings.
function network(value: string) {
  const v4 = ipv4Prefix(value)
  if (v4) return v4.size < 2 ** 32 ? '4:' + v4.start + '/' + v4.size : undefined
  const match = /^([\da-f:]+)(?:\/(\d{1,3}))?$/i.exec(value.trim())
  if (!match || !match[1].includes(':')) return
  const bits = Number(match[2] ?? 128)
  if (bits < 1 || bits > 128) return
  try {
    const [left, right] = new URL('http://[' + match[1] + ']/').hostname.slice(1, -1).split('::')
    const a = left ? left.split(':') : []
    const b = right ? right.split(':') : []
    const words = [...a, ...Array<string>(8 - a.length - b.length).fill('0'), ...b]
    const binary = words.map(word => parseInt(word, 16).toString(2).padStart(16, '0')).join('')
    return '6:' + binary.slice(0, bits)
  } catch {
    // Invalid and partially typed addresses are handled by config validation.
    return
  }
}

export function peerWarnings(local: string[] = [], peer: {
  address?: string, port?: number, persistent_keepalive_interval?: number, allowed_ips?: string[]
}) {
  const warnings: string[] = []
  const host = !!peer.address?.trim()
  const port = !!peer.port
  if (host !== port) warnings.push('incompleteEndpoint')
  if (!host && (peer.persistent_keepalive_interval ?? 0) > 0) warnings.push('unknownEndpoint')
  const prefixes = new Set(local.map(network).filter(Boolean))
  if (peer.allowed_ips?.some(ip => prefixes.has(network(ip)))) warnings.push('sameSubnet')
  return warnings
}
