import { describe,expect,it } from 'vitest'
import { emptyPlan,validSales,type Sales } from './publicSales'

function setup():Sales {
  return {
    Enabled:true, Telegram:true, MiniApp:false, Card:'', Stars:false, WebMethods:null,
    Bot:{enabled:true, mode:'manual', plans:{}, custom_enabled:false, custom:null},
  }
}
describe('Telegram catalogue',()=>{
  it('only requires active inbounds for automatic delivery',()=>{
    const s=setup()
    expect(validSales(s)).toBe(false)
    const p={...emptyPlan(),title:'Unlimited'}
    s.Bot.plans.plan=p
    expect(validSales(s)).toBe(true)
    s.Bot.mode='automatic'
    expect(validSales(s)).toBe(false)
    p.inbounds.push(1)
    expect(validSales(s)).toBe(true)
    p.ipLimit=-1
    expect(validSales(s)).toBe(false)
  })
  it('checks custom pricing without removing inactive plans',()=>{
    const s=setup()
    s.Bot.custom_enabled=true
    const p={...emptyPlan(),title:'Custom'}
    s.Bot.custom=p
    expect(validSales(s)).toBe(false)
    p.price_day=100
    expect(validSales(s)).toBe(true)
    p.max_days=0
    expect(validSales(s)).toBe(false)
  })
})
