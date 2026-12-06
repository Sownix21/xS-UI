import { ref } from 'vue'
export type PanelAppearance = 'classic' | 'liquid'
const key = 'xs-ui-appearance'
export const appearance = ref<PanelAppearance>(localStorage.getItem(key) === 'liquid' ? 'liquid' : 'classic')
export function setAppearance(value: PanelAppearance) {
  appearance.value = value
  localStorage.setItem(key, value)
}
