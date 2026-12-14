<template>
  <v-btn
    size="small"
    variant="text"
    @click="manage()"
  >
    {{ $t('client.deviceLimit') }} · {{ limit }}
  </v-btn>
  <v-dialog
    v-model="open"
    max-width="620"
  >
    <v-card class="pa-5">
      <v-card-title>{{ name }} · {{ devices.length }}/{{ limit }}</v-card-title>
      <p>Forgetting a device frees its slot. Already downloaded configurations keep working.</p>
      <v-list>
        <v-list-item
          v-for="d in devices"
          :key="d.ID"
        >
          <strong>{{ d.Label || d.App }} · {{ d.System }}</strong>
          <div>{{ d.App }} · {{ d.IP }}</div>
          <small>{{ new Date(d.First*1000).toLocaleString() }} → {{ new Date(d.Last*1000).toLocaleString() }}</small>
          <v-btn
            size="small"
            @click="manage(d.ID)"
          >
            Forget
          </v-btn>
        </v-list-item>
      </v-list>
      <v-card-actions>
        <v-btn
          v-if="devices.length"
          color="error"
          @click="manage(0)"
        >
          Reset all
        </v-btn><v-btn @click="open=false">
          Close
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
<script setup lang="ts">
import {ref} from 'vue'
import {operation} from '@/plugins/operations'
const props=defineProps<{id:number,name:string,limit:number}>()
const open=ref(false)
type Device={ID:number,Label:string,App:string,System:string,IP:string,First:number,Last:number}
const devices=ref<Device[]>([])
async function manage(Device?:number){
 if(Device!==undefined&&!window.confirm(Device?'Forget device?':'Forget all devices?'))return
 const result=await operation<Device[]>(Device===undefined?'devices':Device?'forget':'reset',{Client:props.id,Device})
 if(result){devices.value=result;open.value=true}
}
</script>
