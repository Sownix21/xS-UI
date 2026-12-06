import { mountMaterial } from './material.js'
const image = document.querySelector('.liquid-wall')
if (image && 'IntersectionObserver' in window) mountMaterial(document, image, 'main > header,.liquid-account,#groups > section')
