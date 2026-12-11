import { expect, it } from 'vitest'
import { nextPeerAddress } from './wireguard'

it('allocates from the endpoint subnet and skips peer routes', () => {
  expect(nextPeerAddress(['10.0.0.5/29'], [{ allowed_ips: ['10.0.0.0/30'] }])).toBe('10.0.0.4/32')
  expect(nextPeerAddress(['10.0.0.5/31'], [])).toBe('10.0.0.4/32')
  expect(nextPeerAddress(['10.0.0.5/32'], [{ allowed_ips: ['10.0.1.1/32'] }])).toBe('10.0.1.2/32')
})

it('leaves unavailable or IPv6-only addresses for manual entry', () => {
  expect(nextPeerAddress(['10.0.0.1/29'], [{ allowed_ips: ['0.0.0.0/0'] }])).toBeUndefined()
  expect(nextPeerAddress(['fd00::1/64'], [])).toBeUndefined()
})
