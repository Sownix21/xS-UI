// Glisse's WebGL lens, adapted for DOM and Vue lifecycles. See LICENSE.
import { createOpticLens, drawsWhole, invalidateOptics } from './optics.js'
const bevel = { strength: 2, strengthProperty: '--lg-glass-bend', dispersion: .6,
  dispersionProperty: '--lg-glass-dispersion', depth: .3, maxDepth: 36, dome: 0,
  splay: 1, relative: true, bezel: true, paintsLight: true }

export function createSelectionLens(layer, image) {
  const lens = createOpticLens(layer, image, bevel, {
    tune: { depth: .55, bend: .76, dispersion: 3.8, zoom: 1.12, blur: .8, saturate: 1.45, rim: .64 }
  })
  return { draw: invalidateOptics, setActive: lens.setActive, destroy: lens.destroy }
}

export function mountMaterial(root, image, selector) {
  const faces = new Map()
  const resize = new ResizeObserver(entries => {
    for (const entry of entries) faces.get(entry.target)?.lens?.refit()
    invalidateOptics()
  })
  resize.observe(image)
  const reduced = matchMedia('(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)')
  let ended = false, frame = 0
  function remove(el) {
    const face = faces.get(el)
    if (!face) return
    face.lens?.destroy()
    face.layer?.remove()
    faces.delete(el)
    observer.unobserve(el)
    resize.unobserve(el)
  }
  const observer = new IntersectionObserver(entries => {
    for (const entry of entries) {
      const face = faces.get(entry.target)
      if (!face) continue
      if (!entry.isIntersecting) {
        face.lens?.setActive(false)
        continue
      }
      if (!face.lens) {
        const layer = document.createElement('i')
        layer.className = 'lens-face'
        layer.setAttribute('aria-hidden','true')
        entry.target.prepend(layer)
        face.layer = layer
        face.lens = createOpticLens(layer, image, bevel)
      }
      face.lens.setActive(true)
    }
  })
  function sync() {
    frame = 0
    trackDrawer()
    const enabled = !ended && !reduced.matches && image.naturalWidth && drawsWhole(image)
    for (const el of faces.keys()) if (!enabled || !el.isConnected || !el.matches(selector)) remove(el)
    if (!enabled) return
    invalidateOptics()
    for (const el of root.querySelectorAll(selector)) {
      if (faces.has(el)) continue
      faces.set(el,{})
      observer.observe(el)
      resize.observe(el)
    }
  }
  function schedule() { if (!ended && !frame) frame = requestAnimationFrame(sync) }
  const candidates = selector + ',.v-navigation-drawer'
  const changes = new MutationObserver(records => {
    if (records.some(r => [...r.addedNodes,...r.removedNodes].some(n =>
      n.nodeType === 1 && (n.matches(candidates) || n.querySelector(candidates))))) schedule()
    else if (records.some(r => r.removedNodes.length) && [...faces.keys()].some(el => !el.isConnected)) schedule()
  })
  changes.observe(root,{childList:true,subtree:true})
  // A drawer changes class without inserting any nodes. Watch only its own
  // activation to avoid rescanning the document on every ripple or chart tick.
  const classes = new MutationObserver(schedule)
  const trackDrawer = () => {
    classes.disconnect()
    root.querySelectorAll('.v-navigation-drawer').forEach(el =>
      classes.observe(el, { attributes:true, attributeFilter:['class'] }))
  }
  const events = new AbortController()
  const options = { capture:true, passive:true, signal:events.signal }
  for (const event of ['scroll','resize','transitionend','animationend','visibilitychange'])
    window.addEventListener(event, invalidateOptics, options)
  window.addEventListener('pageshow', schedule, options)
  image.addEventListener('load',schedule)
  reduced.addEventListener('change',schedule)
  schedule()
  return () => {
    ended = true
    cancelAnimationFrame(frame)
    events.abort()
    classes.disconnect()
    resize.disconnect()
    changes.disconnect()
    observer.disconnect()
    reduced.removeEventListener('change',schedule)
    image.removeEventListener('load',schedule)
    for (const el of faces.keys()) remove(el)
  }
}
