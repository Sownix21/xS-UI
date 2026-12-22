<template>
  <OptionFields>
    <div
      v-if="o && info"
      class="bot-tools option-form"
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
        <div class="fields brand">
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
          class="welcome"
          :label="cm('welcome')"
          rows="1"
          auto-grow
        />
      </details>
      <details>
        <summary>{{ cm('menu') }} <HelpTip :text="cm('menuHelp')" /></summary>
        <div class="fields customer-menu">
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
            <HelpTip
              v-if="key==='guides'"
              :text="cm('guideHelp')"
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
        <div class="row membership-tools">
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
          class="membership-row"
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
            size="small"
            :aria-label="$t('actions.delete')"
            @click="o.Membership.chats.splice(j,1)"
          />
        </div>
      </details>
      <details>
        <summary>{{ cm('resources') }} <HelpTip :text="cm('resourceHelp')" /></summary>
        <div class="fields limits">
          <v-select
            v-model="o.Timezone"
            :label="cm('zone')"
            :items="zones"
          />
          <v-text-field
            v-model.number="o.CPU"
            label="CPU %"
            type="number"
            min="1"
            max="100"
          />
          <v-text-field
            v-model.number="o.RAM"
            label="RAM %"
            type="number"
            min="1"
            max="100"
          />
        </div>
      </details>
      <details>
        <summary>{{ cm('reminders') }} <HelpTip :text="cm('remindHelp')" /></summary>
        <div class="fields limits">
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
  </OptionFields>
</template>
<script setup lang="ts">
import OptionFields from './OptionFields.vue'
import {ref,onMounted,onBeforeUnmount} from 'vue'
import {cm,numbers} from '@/locales/commerce'
import {operation} from '@/plugins/operations'
import Http from '@/plugins/httputil'
interface Options {
 Name:string,Welcome:string,Support:string,Reminders:boolean,Cooldown:number,Days:number[],Menu:string[]
 Membership:{enabled:boolean,chats:{id:number,title:string,url:string}[]}
 Timezone:string,CPU:number,RAM:number
}
interface Info {
 Options:Options,Pending:number,Failures:number,Last:number,Revision:string,Ack:string,Linked:number
 Jobs:{Created:number,ID:string,Actor:string,Action:string,Target:string,UID:number,Attempts:number,State:string}[]
}
const o=ref<Options>(),info=ref<Info>(),menu=ref<string[]>([]),busy=ref(false),status=ref('')
const date=(v:number)=>new Date(v*1000).toLocaleString()
function move(i:number,d:number){menu.value.splice(i+d,0,...menu.value.splice(i,1))}
const zones = [
 {value:'UTC',title:'UTC'}, {value:'IRAN',title:'Asia/Tehran'},
 {value:'CHINA',title:'Asia/Shanghai'}, {value:'RUSSIA',title:'Europe/Moscow'},
]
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
.bot-tools{container-type:inline-size;display:grid;grid-template-columns:minmax(0,1fr);gap:12px;min-width:0;margin-block:16px}
details{border:1px solid rgba(var(--v-theme-on-surface),.13);background:rgba(var(--v-theme-on-surface),.035);border-radius:18px;padding:14px;min-inline-size:0;overflow-wrap:anywhere}
summary{cursor:pointer;font-weight:600}
.row,.fields{display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin-block:12px}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,260px),1fr))}
.row>.v-input{flex:1 1 155px;min-width:0}
.brand,.welcome{max-width:44rem}
.limits{grid-template-columns:minmax(13rem,18rem) repeat(2,minmax(9rem,12rem))}
.membership-row{display:grid;align-items:center;gap:10px;margin-block:10px;grid-template-columns:minmax(10rem,14rem) minmax(10rem,16rem) minmax(12rem,24rem) auto;max-width:59rem}
.customer-menu{gap:6px 18px;grid-template-columns:repeat(auto-fit,minmax(min(100%,19rem),1fr))}
.customer-menu>.row{margin:0;gap:4px;flex-wrap:nowrap}
.customer-menu>.row>.v-input{flex:1 1 0}
/* Keep the input padding inside the control when nested in a disclosure. */
.bot-tools :deep(.v-field),.bot-tools :deep(.v-field__input){box-sizing:border-box}
.bot-tools :deep(.v-input:not(.v-textarea) .v-field__input){min-height:46px;line-height:20px}
.bot-tools :deep(.v-field--variant-filled.v-field--active .v-field__input){padding-block:20px 5px}
.bot-tools :deep(.v-field__field){min-width:0}
.membership-tools>.v-input{flex:0 1 auto}
.bot-tools :deep(.v-field-label--floating){top:2px}
@container(max-width:40rem){
  .limits{grid-template-columns:repeat(2,minmax(0,1fr))}
  .limits>:first-child{grid-column:1/-1}
  .membership-row{grid-template-columns:minmax(0,1fr) auto}
  .membership-row>.v-input{grid-column:1}
  .membership-row>.v-btn{grid-column:2;grid-row:1}
}
@container(max-width:24rem){.limits{grid-template-columns:minmax(0,1fr)}}
</style>
