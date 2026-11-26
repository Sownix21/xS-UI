interface ListenerSettings {
  webURI: string
  webDomain: string
  webPort: string
  webPath: string
  webCertFile: string
  webKeyFile: string
}

export function restartURL(next: ListenerSettings, previous: ListenerSettings, current: string): string {
  if (next.webURI) {
    const publicURL = new URL(next.webURI)
    if (!['http:', 'https:'].includes(publicURL.protocol)) throw new Error('Invalid panel URI')
    return publicURL.href
  }
  const url = new URL(current)
  if (next.webDomain) {
    url.hostname = next.webDomain.includes(':') ? `[${next.webDomain}]` : next.webDomain
  }
  if (Boolean(next.webCertFile && next.webKeyFile) !== Boolean(previous.webCertFile && previous.webKeyFile)) {
    url.protocol = next.webCertFile && next.webKeyFile ? 'https:' : 'http:'
  }
  if (next.webPort !== previous.webPort) url.port = next.webPort
  if (next.webPath !== previous.webPath) url.pathname = next.webPath.replace(/\/?$/, '/') + 'settings'
  return url.href
}
