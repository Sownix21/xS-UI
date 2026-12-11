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

export function nextPeerAddress(addresses: string[], peers: { allowed_ips?: string[] }[]) {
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
