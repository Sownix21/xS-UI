import { afterEach, describe, expect, it, vi } from 'vitest'
import { createSpring } from './spring'

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('glass lens motion', () => {
  it('settles after dropped frames and stops scheduling work', () => {
    let frame: FrameRequestCallback | undefined
    const request = vi.fn((callback: FrameRequestCallback) => {
      frame = callback
      return 1
    })
    vi.stubGlobal('requestAnimationFrame', request)
    vi.stubGlobal('matchMedia', () => ({ matches: false }))
    const paint = vi.fn()
    const spring = createSpring(0, 576, 38, paint)
    spring.set(1)
    expect(request).toHaveBeenCalledTimes(1)
    frame?.(Number(document.timeline?.currentTime ?? performance.now()) + 1200)
    expect(paint).toHaveBeenLastCalledWith(1)
    spring.set(1)
    expect(request).toHaveBeenCalledTimes(1)
  })

  it('paints the final state immediately with reduced motion', () => {
    vi.stubGlobal('matchMedia', () => ({ matches: true }))
    const paint = vi.fn()
    createSpring(0, 1024, 58.9, paint).set(80)
    expect(paint).toHaveBeenCalledWith(80)
  })
})
