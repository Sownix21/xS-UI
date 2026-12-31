export const TrspTypes = {
  HTTP: 'http',
  WebSocket: 'ws',
  QUIC: 'quic',
  gRPC: 'grpc',
  HTTPUpgrade: "httpupgrade",
  XHTTP: "xhttp"
}

export type TrspType = typeof TrspTypes[keyof typeof TrspTypes]

export type Transport = HTTP|WebSocket|QUIC|gRPC|HTTPUpgrade|XHTTP

interface TransportBasics {
  type: TrspType
}

export interface HTTP extends TransportBasics {
  host?: string[]
  path?: string
  method?: string
  headers?: Record<string, string | string[]>
  idle_timeout?: string
  ping_timeout?: string
}

export interface WebSocket extends TransportBasics {
  path: string
  headers?: {
    Host: string
  }
  max_early_data?: number
  early_data_header_name?: string
}

export type QUIC = TransportBasics

export interface gRPC extends TransportBasics {
  service_name?: string
  idle_timeout?: string
  ping_timeout?: string
  permit_without_stream?: boolean
}

export interface HTTPUpgrade extends TransportBasics {
  host?: string
  path?: string
  headers?: Record<string, string | string[]>
}

export interface XHTTP extends TransportBasics {
  host?: string
  path?: string
  mode?: 'auto' | 'packet-up' | 'stream-up' | 'stream-one'
  headers?: Record<string, string>
  trusted_proxies?: string[]
  client_ip_header?: string
  x_padding_bytes?: string | number
  sc_max_each_post_bytes?: string | number
  sc_min_posts_interval_ms?: string | number
  no_grpc_header?: boolean
  no_sse_header?: boolean
}
