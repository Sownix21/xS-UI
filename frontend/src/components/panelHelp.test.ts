import { describe, expect, it } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { routeLocationKey } from 'vue-router'
import PanelHelp from './PanelHelp.vue'
import { i18n } from '@/locales'
import { guidance, helpText, locales } from '@/locales/panelHelp'
import { controlAt, createGuide } from './panelHelp'

describe('panel guidance',()=>{
  it('covers every language selectable in the panel',()=>{
    expect([...locales].sort()).toEqual([...i18n.global.availableLocales].sort())
    for(const translations of Object.values(guidance)){
      expect(translations).toHaveLength(locales.length)
      expect(translations.every(value=>value.trim().length>0)).toBe(true)
    }
  })
  for(const locale of locales){
    it('matches original controls, current controls and embedded help in '+locale,()=>{
      const messages=i18n.global.getLocaleMessage(locale)
      const lookup=(key:string):unknown=>key.split('.').reduce<unknown>((a,b)=>(a as Record<string,unknown>)?.[b],messages)
      const guide=createGuide(locale,k=>String(lookup(k)||''),k=>lookup(k) as object||{})
      const el=document.createElement('button')
      for(const [key,topic] of [['actions.save','save'],['actions.del','delete'],['client.ipLimit','ip'],['tls.insecure','verify'],['dns.disableCache','cache'],['setting.subEncode','encode']] as const){
        el.setAttribute('aria-label',String(lookup(key)))
        expect(guide(el,'pages.settings'),key).toBe(helpText(locale,topic))
      }
      el.removeAttribute('aria-label')
      el.innerHTML='<i class="mdi mdi-file-edit"></i>'
      expect(guide(el,'pages.clients')).toBe(helpText(locale,'edit'))
      el.innerHTML='<span data-help-text="existing tip"></span>'
      expect(guide(el,'pages.settings')).toBe('existing tip')
    })
  }
  it('handles controls mounted later, without exposing field values',()=>{
    const parent=document.createElement('section')
    parent.innerHTML='<div class="v-input"><div class="v-field"><input type="password" value="sensitive"></div></div>'
    const el=controlAt(parent.querySelector('input'))
    expect(el).toBe(parent.firstElementChild)
    expect(createGuide('en',()=>'')(el!,'pages.settings')).toBe(helpText('en','field'))
    parent.innerHTML='<button data-guide-ui>Help</button>'
    expect(controlAt(parent.querySelector('button'))).toBeUndefined()
  })
})

it('blocks activation while inspecting a dialog action and restores the original description', async()=>{
  const wrapper=mount(PanelHelp,{global:{
    plugins:[i18n],provide:{[routeLocationKey as symbol]:{name:'pages.rules',fullPath:'/rules'}},
    stubs:{VIcon:true},
  }})
  const btn=document.createElement('button')
  btn.dataset.help='delete'
  btn.setAttribute('aria-describedby','warning')
  let fired=0
  btn.addEventListener('click',()=>fired++)
  document.body.appendChild(btn)
  const press=(key:string)=>btn.dispatchEvent(new KeyboardEvent('keydown',{key,bubbles:true,cancelable:true}))
  try{
    press('F1')
    await flushPromises()
    btn.click()
    await flushPromises()
    expect(fired).toBe(0)
    expect(document.getElementById('panel-guide')?.textContent).toBe(helpText('en','delete'))
    expect(btn.getAttribute('aria-describedby')).toBe('warning panel-guide')
    press('Escape')
    await flushPromises()
    expect(btn.getAttribute('aria-describedby')).toBe('warning')
    btn.click()
    expect(fired).toBe(1)
  }finally{
    btn.remove()
    wrapper.unmount()
  }
})
