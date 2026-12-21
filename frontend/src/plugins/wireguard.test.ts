import { expect, it } from 'vitest'
import { createEndpoint } from '@/types/endpoints'
import { nextPeerAddress, peerWarnings } from './wireguard'

it('allocates from the endpoint subnet and skips peer routes', () => {
  expect(nextPeerAddress(['10.0.0.5/29'], [{ allowed_ips: ['10.0.0.0/30'] }])).toBe('10.0.0.4/32')
  expect(nextPeerAddress(['10.0.0.5/31'], [])).toBe('10.0.0.4/32')
  expect(nextPeerAddress(['10.0.0.5/32'], [{ allowed_ips: ['10.0.1.1/32'] }])).toBe('10.0.1.2/32')
})

it('leaves unavailable or IPv6-only addresses for manual entry', () => {
  expect(nextPeerAddress(['10.0.0.1/29'], [{ allowed_ips: ['0.0.0.0/0'] }])).toBeUndefined()
  expect(nextPeerAddress(['fd00::1/64'], [])).toBeUndefined()
})

it('allows a peer to be edited while local addresses are cleared', () => {
  expect(nextPeerAddress(undefined, [])).toBeUndefined()
})

it('flags an identical peer and local prefix, including alternate IPv6 spellings', () => {
  const local = ['10.0.0.1/29', 'fd00::1/64']
  for (const ip of ['10.0.0.2/29', 'fd00:0:0::2/64']) {
    expect(peerWarnings(local, { allowed_ips: [ip] })).toEqual(['sameSubnet'])
  }
  for (const ip of ['10.0.0.2/32', 'fd00::2/128', '10.0.0.8/29', '0.0.0.0/0', '::/0', 'fd:::', '']) {
    expect(peerWarnings(local, { allowed_ips: [ip] })).toEqual([])
  }
})

it('distinguishes a passive peer from incomplete or unreachable keepalive settings', () => {
  expect(peerWarnings([], {})).toEqual([])
  expect(peerWarnings([], { persistent_keepalive_interval: 25 })).toEqual(['unknownEndpoint'])
  expect(peerWarnings([], { address: 'vpn.example' })).toEqual(['incompleteEndpoint'])
  expect(peerWarnings([], { port: 51820 })).toEqual(['incompleteEndpoint'])
  expect(peerWarnings([], { address: 'vpn.example', port: 51820, persistent_keepalive_interval: 25 })).toEqual([])
})

it('restores omitted peer and key arrays on endpoints created through the API', () => {
  const wg = createEndpoint('wireguard', { ext: null, peers: null, address: null })
  expect(wg.address).toEqual([])
  expect(wg.ext.keys).toEqual([])
  expect(wg.peers).toEqual([])
})
