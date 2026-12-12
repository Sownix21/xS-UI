// Adapted from Glisse's segments controller. Vuetify owns selection, focus and keyboard input.
import { createSelectionLens } from '../../../../sub/material/material.js'
import { createSpring } from './spring'

const bars = '.v-tabs, .stats-mode, .stats-periods'
const choices = '.v-tab, .v-btn'
const selected = '[aria-selected="true"], .v-btn--active, .v-tab--selected'

function attach(bar: HTMLElement, image: HTMLImageElement) {
  const lens = document.createElement('span')
  lens.className = 'tab-lens'
  lens.setAttribute('aria-hidden', 'true')
  bar.append(lens)
  const optics = createSelectionLens(lens, image)
  const events = new AbortController()
  const { signal } = events
  const viewport = bar.querySelector<HTMLElement>('.v-slide-group__container')
  let gesture: { id: number, start: number, moved: boolean } | undefined
  let blockClick = false
  let shown = false
  let center = 0
  let width = 0
  let lift = 0
  let frame = 0

  function paint() {
    lens.style.transform = `translate3d(${center - width / 2}px, ${-2 * lift}px, 0) scale(${1 + .09 * lift}, ${1 + .18 * lift})`
    lens.style.setProperty('--lift', String(lift))
    optics.draw()
  }
  const slide = createSpring(0, 1024, 58.9, value => {
    center = value
    paint()
  })
  const stretch = createSpring(0, 1024, 58.9, value => {
    width = value
    lens.style.width = value + 'px'
    paint()
  })
  const rise = createSpring(0, 576, 38, value => {
    lift = value
    paint()
    // Stop sampling as soon as the optical layer is visually transparent.
    if (!gesture && value < .01) optics.setActive(false)
  })

  function place(button: HTMLElement, pointer?: number, instant = false) {
    const rect = button.getBoundingClientRect()
    const box = bar.getBoundingClientRect()
    if (!rect.width || !box.width) return
    const scale = box.width / bar.offsetWidth
    // The tab strip can scroll independently. Keep the lens off the arrows.
    const bounds = viewport?.getBoundingClientRect() ?? box
    const start = Math.max(rect.left, bounds.left)
    const end = Math.min(rect.right, bounds.right)
    if (start >= end) {
      lens.hidden = true
      shown = false
      return
    }
    const half = (end - start) / 2
    const x = Math.max(bounds.left + half, Math.min(bounds.right - half, pointer ?? start + half))
    lens.style.height = rect.height / scale + 'px'
    lens.style.top = ((rect.top - box.top) / scale - bar.clientTop) + 'px'
    lens.hidden = false
    stretch.set(2 * half / scale, instant || !shown)
    slide.set((x - box.left) / scale - bar.clientLeft, instant || !shown)
    shown = true
  }

  function sync(instant = false) {
    if (gesture) return
    const active = bar.querySelector<HTMLElement>(selected)
    if (active) place(active, undefined, instant)
    else lens.hidden = true
  }
  function schedule() {
    if (!frame) frame = requestAnimationFrame(() => {
      frame = 0
      sync()
    })
  }
  function hit(event: PointerEvent) {
    const button = document.elementFromPoint(event.clientX, event.clientY)?.closest<HTMLElement>(choices)
    if (button && bar.contains(button) && !button.matches(':disabled,[aria-disabled="true"],.v-slide-group__next,.v-slide-group__prev')) return button
  }

  bar.addEventListener('pointerdown', event => {
    if (event.button || !event.isPrimary || gesture) return
    blockClick = false
    const button = hit(event)
    if (!button) return
    gesture = { id: event.pointerId, start: event.clientX, moved: false }
    slide.tune(2500, 94)
    place(button)
    optics.setActive(true)
    rise.set(1)
  }, { signal })
  window.addEventListener('pointermove', event => {
    if (gesture?.id !== event.pointerId) return
    if (!gesture.moved) {
      if (Math.abs(event.clientX - gesture.start) < 5) return
      gesture.moved = true
      bar.setPointerCapture(event.pointerId)
    }
    const button = hit(event)
    if (button) place(button, event.clientX)
  }, { signal, passive: true })
  function finish(event?: PointerEvent) {
    if (!gesture || (event && event.pointerId !== gesture.id)) return
    const { moved } = gesture
    gesture = undefined
    slide.tune(1024, 58.9)
    rise.set(0)
    if (moved && event?.type === 'pointerup') {
      const button = hit(event)
      blockClick = true
      button?.click()
    }
    schedule()
  }
  window.addEventListener('pointerup', finish, { signal })
  window.addEventListener('pointercancel', finish, { signal })
  window.addEventListener('blur', () => finish(), { signal })
  bar.addEventListener('lostpointercapture', event => {
    if (event.target === bar) finish(event)
  }, { signal })
  bar.addEventListener('click', event => {
    if (blockClick && event.detail > 0) {
      event.preventDefault()
      event.stopImmediatePropagation()
      blockClick = false
    }
  }, { signal, capture: true })
  bar.addEventListener('scroll', () => sync(true), { signal, capture: true, passive: true })
  const changes = new MutationObserver(schedule)
  changes.observe(bar, { subtree: true, attributes: true, attributeFilter: ['class', 'aria-selected'] })
  const size = new ResizeObserver(() => sync(true))
  size.observe(bar)
  bar.querySelectorAll(choices).forEach(button => size.observe(button))
  sync(true)
  return () => {
    events.abort()
    changes.disconnect()
    size.disconnect()
    cancelAnimationFrame(frame)
    rise.stop()
    stretch.stop()
    slide.stop()
    optics.destroy()
    lens.remove()
  }
}

export function mountTabLenses(image: HTMLImageElement) {
  const attached = new Map<HTMLElement, () => void>()
  const simple = matchMedia('(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)')
  function clear() {
    for (const dispose of attached.values()) dispose()
    attached.clear()
  }
  function scan(root: Element | Document) {
    if (simple.matches) return
    const add = (bar: HTMLElement) => {
      if (bar.isConnected && !attached.has(bar)) attached.set(bar, attach(bar, image))
    }
    if (root instanceof HTMLElement && root.matches(bars)) add(root)
    root.querySelectorAll<HTMLElement>(bars).forEach(add)
  }
  const observer = new MutationObserver(records => {
    for (const [bar, dispose] of attached) {
      if (!bar.isConnected) {
        dispose()
        attached.delete(bar)
      }
    }
    for (const record of records) {
      for (const node of record.addedNodes) if (node instanceof HTMLElement) scan(node)
    }
  })
  const update = () => simple.matches ? clear() : scan(document)
  simple.addEventListener('change', update)
  observer.observe(document.body, { subtree: true, childList: true })
  update()
  return () => {
    observer.disconnect()
    simple.removeEventListener('change', update)
    clear()
  }
}
