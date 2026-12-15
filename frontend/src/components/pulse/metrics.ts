export interface PathStats {
  Opened: number
  Closed: number
  Early: number
  Replied: number
  Up: number
  Down: number
  DurationMS: number
}
export interface PathRow extends PathStats {
  ASN: number
  ISP: string
  Organization: string
  Country: string
  Region: string
  Lat: number
  Lon: number
  Located: boolean
  Inbound: string
  Protocol: string
  Transport: string
}
export type Summary = PathStats & { label: string }
export function summarize(rows: PathRow[], key: (row:PathRow)=>string) {
  const sums = new Map<string, Summary>()
  for (const row of rows) {
    const label = key(row)
    const group = sums.get(label) ?? { label, Opened:0, Closed:0, Early:0, Replied:0, Up:0, Down:0, DurationMS:0 }
    group.Opened += row.Opened
    group.Closed += row.Closed
    group.Early += row.Early
    group.Replied += row.Replied
    group.Up += row.Up
    group.Down += row.Down
    group.DurationMS += row.DurationMS
    sums.set(label, group)
  }
  return [...sums.values()].sort((a,b)=> b.Opened - a.Opened || b.Closed - a.Closed || a.label.localeCompare(b.label))
}
export const provider = (r:Pick<PathRow,'ISP'|'ASN'>) => r.ASN ? r.ISP+' · AS'+r.ASN : r.ISP
export const region = (r:PathRow) => [r.Country || 'Unknown', r.Region].filter(Boolean).join(' · ')
export const percent = (n:number,total:number) => total ? (100*n/total).toFixed(1)+'%' : '—'
export const point = (r:PathRow) => r.Lon+','+r.Lat
export function heatCells(rows:PathRow[], metric: 'Opened'|'Early'|'Traffic') {
  const located = rows.filter(r=>r.Located)
  const names = new Map(located.map(r=>[point(r), region(r)]))
  const cells = summarize(located,point).map(s=>{
    const [lon,lat] = s.label.split(',').map(Number)
    const value = metric==='Traffic' ? s.Up+s.Down : s[metric]
    return {...s, name:names.get(s.label), x:1800+10*lon, y:900-10*lat, value}
  }).filter(c=>c.value>0)
  const peak = cells.reduce((n,c)=>Math.max(n,c.value),1)
  return cells.map(c=>({...c, intensity:Math.log1p(c.value)/Math.log1p(peak)}))
}

export interface Health extends Pick<PathRow,'ASN'|'ISP'|'Inbound'|'Protocol'|'Opened'|'Closed'|'Early'|'Replied'> {
  OtherClosed:number
  OtherEarly:number
  Baseline:number
  Kind:string
}
export function issueKey(kind:string) {
  return kind==='Possible outage'?'possible':kind==='No replies'?'noReply':'degraded'
}
export function assessment(r:Health) {
  if(r.Kind==='Possible outage')return {key:'possible',priority:0,color:'error'}
  if(r.Closed<20)return {key:'limited',priority:4,color:'secondary'}
  if(!r.Replied)return {key:'noReply',priority:1,color:'error'}
  if(r.Kind||r.Early*2>=r.Closed)return {key:'degraded',priority:2,color:'warning'}
  if(r.Early*5>=r.Closed)return {key:'watch',priority:3,color:'warning'}
  return {key:'normal',priority:5,color:'success'}
}
