import { pulseMessages } from '@/locales/pulse'
import { describe, expect, it } from 'vitest'
import { quality, signals, meanMS, assessment, heatCells, percent, provider, summarize, type PathRow } from './metrics'

const row: PathRow = {
  ASN:197207, ISP:'MCI', Organization:'', Country:'IR', Region:'Tehran',
  Lat:36, Lon:51, Located:true, Inbound:'A', Protocol:'vless', Transport:'tcp',
  Opened:10, Closed:10, Early:2, Replied:7, Up:150, Down:300, DurationMS:500
}
describe('Pulse comparisons', () => {
  it('uses the combined denominator and keeps separate ASNs distinct', () => {
    const groups = summarize([row, {...row, Inbound:'B', Closed:90, Early:1}, {...row, ASN:1}], provider)
    expect(groups).toHaveLength(2)
    expect(percent(groups[0].Early, groups[0].Closed)).toBe('3.0%')
    expect(percent(0,0)).toBe('—')
  })
  it('combines coincident points and never puts unknown origins on the map', () => {
    const cells = heatCells([row, {...row, Protocol:'tuic'}, {...row, Located:false}], 'Traffic')
    expect(cells).toHaveLength(1)
    expect(cells[0]).toMatchObject({value:900, x:2310, y:540, intensity:1})
    expect(heatCells([{...row, Early:0}],'Early')).toEqual([])
  })
})

it('separates limited traffic from failures and silence', () => {
  const h={...row,OtherClosed:0,OtherEarly:0,Kind:'',Baseline:0}
  expect(assessment({...h,Closed:0,Replied:0}).key).toBe('limited')
  expect(assessment({...h,Closed:22,Replied:0}).key).toBe('noReply')
  expect(assessment({...h,Closed:22,Early:14}).key).toBe('degraded')
  expect(assessment({...h,Closed:22,Early:1}).key).toBe('normal')
  expect(assessment({...h,Closed:0,Kind:'Possible outage'}).key).toBe('possible')
})

it('keeps all Pulse messages and placeholders available across locales', () => {
  const shape = (messages:Record<string,string>) =>
    Object.fromEntries(Object.entries(messages).map(([k,v])=>[k,v.match(/\{\w+\}/g)?.sort()??[]]))
  for(const messages of Object.values(pulseMessages)){
    expect(shape(messages)).toEqual(shape(pulseMessages.en))
  }
})

it('reports weighted measurements and keeps missing telemetry distinct from zero',()=>{
  const [sample]=summarize([row,{...row, TCPSamples:5, RTTMicros:1600000, AuthFailures:1, Segments:200, Retransmits:15}],provider)
  expect(quality(row)).toBeNull()
  expect(quality(sample)).toBe(74)
  expect(meanMS(sample.RTTMicros,sample.TCPSamples)).toBe('320.0 ms')
  expect(meanMS(0,0)).toBe('—')
  expect(signals(sample)).toEqual(['authSignal','lossSignal','rttSignal'])
})
