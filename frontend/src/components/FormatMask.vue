<template>
  <div>
    <h4>{{ $t('release.formats') }}</h4>
    <p>{{ $t('release.maskHint') }}</p>
    <div class="d-flex flex-wrap ga-3">
      <v-switch
        v-for="(name,i) in names"
        :key="name"
        hide-details
        color="primary"
        :label="name"
        :disabled="Boolean(locked & (1 << i))"
        :model-value="!((locked | (modelValue ?? 0)) & (1 << i))"
        @update:model-value="on => change(i,!!on)"
      />
    </div>
  </div>
</template>
<script setup lang="ts">
import { ref,onMounted } from 'vue'
import { operation } from '@/plugins/operations'
const names=['Links','sing-box JSON','Clash','Hiddify','Happ','GhostLane']
const props=defineProps<{modelValue?: number, global?: boolean}>()
const emit=defineEmits<{ 'update:modelValue':[number] }>()
const locked=ref(0)
onMounted(async()=>{
  if(!props.global) locked.value=(await operation<{Disabled:number}>('distribution'))?.Disabled??0
})
function change(i:number,on:boolean){
  const mask=props.modelValue??0
  emit('update:modelValue',on?mask&~(1<<i):mask|(1<<i))
}
</script>
