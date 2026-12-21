<template>
  <div
    v-if="o && info"
    class="bot-tools"
  >
    <details>
      <summary>{{ cm('health') }} · {{ info.Last?date(info.Last):'—' }} {{ info.Last && Date.now()/1000-info.Last<60 && info.Revision===info.Ack?'✓':'' }} <HelpTip :text="cm('syncHelp')" /></summary>
      <div class="row">
        <span>{{ cm('linked') }} · {{ info.Linked }}</span><span>{{ cm('pending') }} · {{ info.Pending }}</span>
        <span>{{ cm('failed') }} · {{ info.Failures }}</span>
        <small>{{ cm('synced') }} · {{ info.Ack.slice(0,8)||'—' }} / {{ info.Revision.slice(0,8) }}</small>
      </div>
      <div class="row">
        <v-btn
          v-for="k in ['sync','restart','test']"
          :key="k"
          :disabled="busy"
          @click="run(k)"
        >
          {{ cm(k) }}
        </v-btn>
      </div>
      <details>
        <summary>{{ cm('activity') }}</summary>
        <p
          v-for="j in info.Jobs"
          :key="j.ID"
        >
          {{ date(j.Created) }} · {{ j.Actor }} · {{ cm(j.Action) }} {{ j.Target||j.UID }} · {{ j.State }} ({{ j.Attempts }})
        </p>
      </details>
    </details>
    <details>
      <summary>{{ cm('branding') }} <HelpTip :text="cm('brandHelp')" /></summary>
      <div class="fields">
        <v-text-field
          v-model.trim="o.Name"
          :label="cm('name')"
          maxlength="48"
        />
        <v-text-field
          v-model.trim="o.Support"
          :label="cm('support')"
          placeholder="https://t.me/…"
          dir="ltr"
        />
      </div>
      <v-textarea
        v-model="o.Welcome"
        :label="cm('welcome')"
        rows="2"
        auto-grow
      />
    </details>
    <details>
      <summary>{{ cm('menu') }} <HelpTip :text="cm('menuHelp')" /></summary>
      <div class="fields">
        <div
          v-for="(key,index) in menu"
          :key="key"
          class="row"
        >
          <v-switch
            v-model="o.Menu"
            :value="key"
            :label="cm(key)"
            hide-details
          />
          <v-btn
            size="small"
            variant="text"
            icon="mdi-arrow-up"
            :disabled="!index"
            :aria-label="'↑ '+cm(key)"
            @click="move(index,-1)"
          />
          <v-btn
            size="small"
            variant="text"
            icon="mdi-arrow-down"
            :disabled="index===menu.length-1"
            :aria-label="'↓ '+cm(key)"
            @click="move(index,1)"
          />
        </div>
      </div>
    </details>
    <details>
      <summary>{{ cm('membership') }} <HelpTip :text="cm('memberHelp')" /></summary>
      <div class="row">
        <v-switch
          v-model="o.Membership.enabled"
          :label="cm('membership')"
          hide-details
        />
        <v-btn
          :disabled="o.Membership.chats.length>=8"
          @click="o.Membership.chats.push({id:0,title:'',url:''})"
        >
          + Telegram
        </v-btn>
      </div>
      <div
        v-for="(chat,j) in o.Membership.chats"
        :key="j"
        class="row"
      >
        <v-text-field
          v-model.number="chat.id"
          label="Telegram ID"
          type="number"
          max="-1"
        />
        <v-text-field
          v-model.trim="chat.title"
          :label="cm('name')"
        />
        <v-text-field
          v-model.trim="chat.url"
          label="https://t.me/"
          dir="ltr"
        />
        <v-btn
          icon="mdi-delete-outline"
          :aria-label="$t('actions.delete')"
          @click="o.Membership.chats.splice(j,1)"
        />
      </div>
    </details>
    <details>
      <summary>{{ cm('guides') }} <HelpTip :text="cm('guideHelp')" /></summary>
      <div class="row">
        <v-switch
          v-model="o.Guides.enabled"
          :label="cm('guides')"
          hide-details
        />
        <v-btn
          :disabled="o.Guides.guides.length>=20"
          @click="addGuide"
        >
          + {{ cm('guides') }}
        </v-btn>
      </div>
      <section
        v-for="(g,j) in o.Guides.guides"
        :key="g.id"
      >
        <div class="row">
          <v-text-field
            v-model.trim="g.title"
            :label="cm('name')"
            maxlength="48"
          />
          <v-btn
            icon="mdi-delete-outline"
            :aria-label="$t('actions.delete')"
            @click="o.Guides.guides.splice(j,1)"
          />
        </div>
        <div
          v-for="(m,k) in g.messages"
          :key="k"
          class="row"
        >
          <v-textarea
            v-if="m.type==='text'"
            v-model="m.text"
            :label="g.title"
            rows="2"
            auto-grow
          />
          <v-text-field
            v-else
            v-model="m.caption"
            :label="m.type"
          />
          <v-btn
            icon="mdi-minus"
            :aria-label="$t('actions.delete')"
            @click="g.messages.splice(k,1)"
          />
        </div>
        <v-btn
          :disabled="g.messages.length>=30"
          @click="g.messages.push({type:'text',text:''})"
        >
          + {{ cm('instructions') }}
        </v-btn>
      </section>
    </details>
    <details>
      <summary>{{ cm('reminders') }} <HelpTip :text="cm('remindHelp')" /></summary>
      <div class="fields">
        <v-switch
          v-model="o.Reminders"
          :label="cm('reminders')"
          hide-details
        />
        <v-text-field
          :model-value="o.Days?.join(', ')"
          :label="cm('days')"
          @change="o.Days=numbers($event.target.value)"
        />
        <v-text-field
          v-model.number="o.Cooldown"
          :label="cm('cooldown')"
          type="number"
          min="1"
        />
      </div>
    </details>
    <div class="row">
      <v-btn
        :loading="busy"
        color="primary"
        @click="save"
      >
        {{ $t('actions.save') }} · Telegram
      </v-btn>
      <span role="status">{{ status }}</span>
    </div>
  </div>
</template>
<script setup lang="ts">
import {ref,onMounted,onBeforeUnmount} from 'vue'
import {cm,numbers} from '@/locales/commerce'
import {operation} from '@/plugins/operations'
import Http from '@/plugins/httputil'
interface Options {
 Name:string,Welcome:string,Support:string,Reminders:boolean,Cooldown:number,Days:number[],Menu:string[]
 Membership:{enabled:boolean,chats:{id:number,title:string,url:string}[]}
 Guides:{enabled:boolean,guides:{title:string,id:string,messages:{type:string,text?:string,caption?:string}[]}[]}
}
interface Info {
 Options:Options,Pending:number,Failures:number,Last:number,Revision:string,Ack:string,Linked:number
 Jobs:{Created:number,ID:string,Actor:string,Action:string,Target:string,UID:number,Attempts:number,State:string}[]
}
const o=ref<Options>(),info=ref<Info>(),menu=ref<string[]>([]),busy=ref(false),status=ref('')
const date=(v:number)=>new Date(v*1000).toLocaleString()
function move(i:number,d:number){menu.value.splice(i+d,0,...menu.value.splice(i,1))}
function addGuide(){
 const id=Array.from(crypto.getRandomValues(new Uint8Array(6)),n=>n.toString(16).padStart(2,'0')).join('')
 o.value?.Guides.guides.push({id,title:'',messages:[{type:'text',text:''}]})
}
async function load(reset=false){
 const r=await operation<Info>('botInfo')
 if(!r)return
 info.value=r
 if(!o.value||reset){
 o.value=r.Options
 menu.value=[...new Set([...r.Options.Menu,'usage','buy','renew','wallet','history','devices','apps','guides','support'])]
 }
}
async function save(){
 if(!o.value)return
 busy.value=true
 status.value=''
 try{
 o.value.Menu=menu.value.filter(k=>o.value?.Menu.includes(k))
 if(await operation('botSave',{Payload:o.value})){await load(true);status.value=cm('saved')}
 }finally{busy.value=false}
}
async function run(k:string){
 busy.value=true
 try{
 if(k==='restart')await Http.post('api/telegram/restart',{})
 else if(k==='test')await operation('testAlert')
 else await operation('botJob',{Mode:'sync'})
 await load()
 }finally{busy.value=false}
}
let timer:ReturnType<typeof setInterval>
onMounted(()=>{void load();timer=setInterval(()=>{if(!document.hidden&&!busy.value)void load()},20000)})
onBeforeUnmount(()=>clearInterval(timer))
</script>
<style scoped>
.bot-tools{display:grid;gap:12px;min-width:0;margin-block:16px}
details{border:1px solid rgba(var(--v-theme-on-surface),.13);background:rgba(var(--v-theme-on-surface),.035);border-radius:18px;padding:14px;min-inline-size:0;overflow-wrap:anywhere}
summary{cursor:pointer;font-weight:600}
.row,.fields{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-block:12px}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,260px),1fr))}
.row>.v-input{flex:1 1 155px;min-width:0}
</style>
