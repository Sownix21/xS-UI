<template>
  <section class="option-box manual-settings">
    <header>
      <v-switch
        v-model="m.Enabled"
        :label="cm('manual')"
        color="primary"
        hide-details
      />
      <HelpTip :text="cm('manualHelp')" />
      <v-switch
        v-if="m.Enabled"
        v-model="m.Preferred"
        :label="cm('preferred')"
        hide-details
      >
        <template #append>
          <HelpTip :text="cm('priorityHelp')" />
        </template>
      </v-switch>
    </header>
    <template v-if="m.Enabled">
      <div class="fields">
        <v-select
          v-model="m.Channels"
          :label="cm('channels')"
          :items="items(channels.slice(0,3))"
          multiple
          chips
        >
          <template #append>
            <HelpTip :text="cm('scopeHelp')" />
          </template>
        </v-select>
        <v-select
          v-model="m.Kinds"
          :label="cm('kinds')"
          :items="items(['new','renew','addon','wallet'])"
          multiple
          chips
        >
          <template #append>
            <HelpTip :text="cm('scopeHelp')" />
          </template>
        </v-select>
        <v-select
          v-model="m.Currency"
          :label="cm('currency')"
          :items="['TOMAN','IRR','USD','EUR','CNY','RUB']"
        >
          <template #append>
            <HelpTip :text="cm('explain')" />
          </template>
        </v-select>
        <v-text-field
          v-model.trim="m.Card"
          :label="cm('card')"
          dir="ltr"
        >
          <template #append>
            <HelpTip :text="cm('bankHelp')" />
          </template>
        </v-text-field>
        <v-text-field
          v-model.trim="m.IBAN"
          label="IBAN"
          dir="ltr"
        >
          <template #append>
            <HelpTip :text="cm('bankHelp')" />
          </template>
        </v-text-field>
        <v-text-field
          v-model.trim="m.Holder"
          :label="cm('holder')"
        >
          <template #append>
            <HelpTip :text="cm('bankHelp')" />
          </template>
        </v-text-field>
        <v-select
          v-model="m.Proof"
          :items="items(['image','reference','both'])"
          :label="cm('proof')"
        >
          <template #append>
            <HelpTip :text="cm('proofHelp')" />
          </template>
        </v-select>
        <v-text-field
          v-model.number="m.Hours"
          type="number"
          min="1"
          max="720"
          :label="cm('timeout')"
        >
          <template #append>
            <HelpTip :text="cm('proofHelp')" />
          </template>
        </v-text-field>
        <v-select
          v-model="m.InstructionLanguage"
          :label="cm('instructionLanguage')"
          :items="instructionLanguages"
        >
          <template #append>
            <HelpTip :text="cm('bankHelp')" />
          </template>
        </v-select>
      </div>
      <v-textarea
        v-model="m.Instructions[m.InstructionLanguage]"
        rows="2"
        auto-grow
        :label="cm('instructions')+' · '+m.InstructionLanguage"
        maxlength="1500"
        dir="auto"
      >
        <template #append>
          <HelpTip :text="cm('bankHelp')" />
        </template>
      </v-textarea>
      <template v-if="m.Channels.includes('telegram') && m.Kinds.includes('renew')">
        <header><strong>{{ cm('renew') }}</strong><HelpTip :text="cm('terms')" /></header>
        <div class="fields">
          <v-text-field
            v-model.number="m.Monthly"
            min="0"
            type="number"
            :label="cm('monthly')+' · '+m.Currency"
          >
            <template #append>
              <HelpTip :text="cm('terms')" />
            </template>
          </v-text-field>
          <v-text-field
            :model-value="m.Months?.join(', ')"
            :label="cm('months')"
            @change="m.Months=numbers($event.target.value)"
          >
            <template #append>
              <HelpTip :text="cm('terms')" />
            </template>
          </v-text-field>
          <v-text-field
            :model-value="m.Days?.join(', ')"
            :label="cm('days')"
            @change="m.Days=numbers($event.target.value)"
          >
            <template #append>
              <HelpTip :text="cm('terms')" />
            </template>
          </v-text-field>
        </div>
      </template>
    </template>
    <v-btn
      :loading="busy"
      color="primary"
      @click="$emit('save')"
    >
      {{ $t('actions.save') }}
    </v-btn>
  </section>
</template>
<script setup lang="ts">
import {cm,items,numbers,channels,instructionLanguages,type ManualSettings} from '@/locales/commerce'
const m=defineModel<ManualSettings>({required:true})
defineProps<{busy:boolean}>()
defineEmits<{save:[]}>()
</script>
<style scoped>
.manual-settings{display:grid;gap:14px;min-width:0}
header{display:flex;align-items:center;gap:12px;flex-wrap:wrap}
.fields{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,235px),1fr));gap:14px;align-items:start}
.fields :deep(.v-field--variant-filled) { min-height: 57px; }
.fields :deep(.v-field--variant-filled.v-field--active .v-field__input) { padding-block: 24px 7px; }
.fields :deep(.v-field-label--floating) { top: 3px; }
.manual-settings>.v-btn{justify-self:start}
</style>
