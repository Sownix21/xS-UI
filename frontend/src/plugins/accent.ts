import { ref } from 'vue'

export const palette:Record<string,string>={
  emerald:'#0d966a', ocean:'#287add', violet:'#8555cf', cyan:'#008caa',
  amber:'#d48706', rose:'#ce4768', graphite:'#627185'
}
const valid=(color:string)=>/^#[0-9a-f]{6}$/i.test(color)
const initial=localStorage.getItem('xsAccent')||''
export const accent=ref(valid(initial)?initial:'')
export function accentColor(dark:boolean, fallback:string){
  if(!accent.value)return fallback
  const rgb=accent.value.slice(1).match(/../g)!.map(s=>parseInt(s,16))
  const lightness=()=>rgb.reduce((v,n,i)=>v+[.2126,.7152,.0722][i]*Math.pow(n/255,2.2),0)
  while(dark ? lightness()<.5 : lightness()>.145){
    for(let i=0;i<3;i++)rgb[i]=Math.round(rgb[i]*.9+(dark?25.5:0))
  }
  return '#'+rgb.map(n=>n.toString(16).padStart(2,'0')).join('')
}
export function applyAccent(color:string){
  accent.value=valid(color)?color:''
  const root=document.documentElement
  root.toggleAttribute('data-accent',!!accent.value)
  for(const mode of ['light','dark']){
    const hex=accentColor(mode==='dark','#000000')
    root.style.setProperty('--xs-'+mode,hex.slice(1).match(/../g)!.map(s=>parseInt(s,16)).join(','))
  }
}
applyAccent(accent.value)
