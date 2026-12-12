import { mountMaterial } from './material.js'
const image = document.querySelector('.liquid-wall')
if (image && 'IntersectionObserver' in window && 'ResizeObserver' in window && !matchMedia('(pointer: coarse)').matches) mountMaterial(document, image, 'main > header,.liquid-account,#groups > section')
