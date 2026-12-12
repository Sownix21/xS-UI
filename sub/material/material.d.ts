export function mountMaterial(root: Document, image: HTMLImageElement, selector: string): () => void
export function createSelectionLens(layer: HTMLElement, image: HTMLImageElement): {
  draw(): void
  setActive(active: boolean): void
  destroy(): void
}
