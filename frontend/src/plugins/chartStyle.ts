import type { ScriptableContext } from 'chart.js'

export function areaSeries(color: string) {
  return {
    borderColor: color,
    borderWidth: 2.5,
    cubicInterpolationMode: 'monotone' as const,
    pointRadius: 0,
    pointHoverRadius: 4,
    fill: true,
    backgroundColor({ chart }: ScriptableContext<'line'>) {
      if (!chart.chartArea) return color + '20'
      const { top, bottom } = chart.chartArea
      const gradient = chart.ctx.createLinearGradient(0, top, 0, bottom)
      gradient.addColorStop(0, color + '55')
      gradient.addColorStop(1, color + '03')
      return gradient
    },
  }
}
