<template>
  <div>
    <h4>{{ $t('release.formats') }}</h4>
    <div class="format-grid">
      <v-switch
        v-for="(name,i) in names"
        :key="name"
        hide-details
        color="primary"
        :label="name"
        :disabled="Boolean(locked & (1 << i))"
        :model-value="!((locked | (modelValue ?? 0)) & (1 << i))"
        @update:model-value="on => change(i,!!on)"
      >
        <template #append>
          <HelpTip :text="$t('release.format'+i)+' · '+$t(global ? 'release.globalFormatHelp' : 'release.maskHint')" />
        </template>
      </v-switch>
    </div>
  </div>
</template>
<script setup lang="ts">
import { ref,onMounted } from 'vue'
import { operation } from '@/plugins/operations'
const names=['Links','JSON','Clash','Hiddify','Happ','GhostLane']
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

<style scoped>
.format-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,11rem),1fr)); gap:4px 12px; margin-top:8px; }
</style>
