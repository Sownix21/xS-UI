export interface BotPlan {
  title: string
  currency: string
  price: number
  days: number
  volume: number
  delayed: boolean
  reset_days: number
  active: boolean
  inbounds: number[]
  group: string
  desc: string
  remark: string
  price_gb: number
  price_day: number
  max_gb: number
  max_days: number
  ipLimit: number
  connectionLimit: number
  deviceLimit: number
  deviceStrict: boolean
  uploadMbps: number
  downloadMbps: number
}
export interface Sales {
  Enabled: boolean
  Telegram: boolean
  MiniApp: boolean
  Stars: boolean
  WebMethods: string[] | null
  Card: string
  Bot: {
    enabled: boolean
    mode: 'automatic' | 'manual'
    plans: Record<string,BotPlan>
    custom_enabled: boolean
    custom: BotPlan | null
  }
}
export interface SalesOrder {
  user_id: number
  created: number
  name: string
  status: string
  notified: boolean
  client_id: number
  plan: Pick<BotPlan, 'title'|'currency'|'price'>
}
export function emptyPlan():BotPlan {
  return {
    title:'', price:1, currency:'TOMAN', days:30, volume:0, delayed:false, reset_days:0,
    active:true, inbounds:[], group:'', desc:'', remark:'', price_gb:0, price_day:0, max_gb:1000, max_days:365,
    ipLimit:0, connectionLimit:0, deviceLimit:0, deviceStrict:false, uploadMbps:0, downloadMbps:0,
  }
}
export function validSales(s:Sales) {
  const b=s.Bot
  const selling=s.Enabled && s.Telegram && b.enabled
  const plans=Object.values(b.plans)
  const custom=b.custom
  const integer=(n:number,min:number,max:number)=>Number.isInteger(n) && n>=min && n<=max
  if (selling && !b.custom_enabled && !plans.some(p=>p.active)) return false
  if (b.custom_enabled && !custom) return false
  if (custom && (!integer(custom.price_gb,0,1e9) || !integer(custom.price_day,0,1e9) ||
      !integer(custom.max_gb,1,1e6) || !integer(custom.max_days,1,3650) ||
      !(custom.price_gb || custom.price_day) || custom.volume % (2**30) !== 0 ||
      custom.max_gb*custom.price_gb+custom.max_days*custom.price_day>1e15)) return false
  if (custom) plans.push(custom)
  return plans.every(p=>{
    const active=b.custom_enabled ? p===custom : p!==custom && p.active
    return p.title?.trim() && integer(p.price,1,1e15) && integer(p.days,1,3650) &&
      integer(p.volume,0,1e18) && integer(p.reset_days,0,3650) &&
      [p.ipLimit,p.connectionLimit,p.deviceLimit,p.uploadMbps,p.downloadMbps].every(n=>integer(n,0,4294967295)) &&
      (!selling || b.mode!=='automatic' || !active || p.inbounds.length>0)
  })
}
