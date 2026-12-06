// Glisse's WebGL lens, adapted for DOM and Vue lifecycles. See LICENSE.
import { createOpticLens, drawsWhole } from './optics.js'
const bevel = { strength: 2, strengthProperty: '--lg-glass-bend', dispersion: .6,
  dispersionProperty: '--lg-glass-dispersion', depth: .3, maxDepth: 36, dome: 0,
  splay: 1, relative: true, bezel: true, paintsLight: true }

export function mountMaterial(root, image, selector) {
  const faces = new Map()
  const reduced = matchMedia('(prefers-reduced-transparency: reduce), (prefers-contrast: more), (forced-colors: active)')
  let ended = false, frame = 0
  function remove(el) {
    const face = faces.get(el)
    if (!face) return
    face.lens?.destroy()
    face.layer?.remove()
    faces.delete(el)
    observer.unobserve(el)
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
    const enabled = !ended && !reduced.matches && image.naturalWidth && drawsWhole(image)
    for (const el of faces.keys()) if (!enabled || !el.isConnected || !el.matches(selector)) remove(el)
    if (!enabled) return
    for (const el of root.querySelectorAll(selector)) {
      if (faces.has(el)) continue
      faces.set(el,{})
      observer.observe(el)
    }
  }
  function schedule() { if (!ended && !frame) frame = requestAnimationFrame(sync) }
  const changes = new MutationObserver(records => {
    if (records.some(r => [...r.addedNodes,...r.removedNodes].some(n =>
      n.nodeType === 1 && !n.matches('.lens-face,.lg-drawn,canvas')))) schedule()
  })
  changes.observe(root,{childList:true,subtree:true})
  image.addEventListener('load',schedule)
  reduced.addEventListener('change',schedule)
  schedule()
  return () => {
    ended = true
    cancelAnimationFrame(frame)
    changes.disconnect()
    observer.disconnect()
    reduced.removeEventListener('change',schedule)
    image.removeEventListener('load',schedule)
    for (const el of faces.keys()) remove(el)
  }
}
