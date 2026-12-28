<template>
    <v-dialog width="600" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('Update value') }}</template>
            <template #subtitle>{{ checkBox?.name }}</template>
            <v-card-text>
                <div class="text-medium-emphasis mb-4">{{ tt('savingsCheckHint') }}</div>
                <div class="text-medium-emphasis mb-4">{{ tt('savingsCheckSourceHint') }}</div>
                <v-row>
                    <v-col cols="12">
                        <amount-input :label="tt('Value the bank shows')" :currency="checkBox?.currency || ui.defaultCurrency.value" :show-currency="true"
                                      :persistent-placeholder="true" v-model="value"
                                      @update:model-value="suggestion = null" />
                    </v-col>
                </v-row>
    
                <template v-if="suggestion">
                    <div class="d-flex justify-space-between">
                        <span class="text-medium-emphasis">{{ tt('In the app') }}</span>
                        <span>{{ ui.formatCents(suggestion.recordedBalance, checkBox?.currency) }}</span>
                    </div>
                    <div class="d-flex justify-space-between" v-if="suggestion.expectedValue !== suggestion.recordedBalance">
                        <span class="text-medium-emphasis">{{ tt('Expected with yield') }}</span>
                        <span>{{ ui.formatCents(suggestion.expectedValue, checkBox?.currency) }}</span>
                    </div>
                    <div class="d-flex justify-space-between mb-3">
                        <span class="text-medium-emphasis">{{ tt('Difference') }}</span>
                        <span>{{ formatSignedCents(suggestion.difference, checkBox?.currency) }}</span>
                    </div>
    
                    <v-radio-group v-model="check.kind" :label="tt('What was it?')">
                        <v-radio :key="kind" :value="kind" :label="checkKindLabel(kind)" v-for="kind in suggestion.allowed" />
                    </v-radio-group>
    
                    <v-select :label="check.kind === 'deposit' ? tt('Money came from') : tt('Money went to')"
                              item-title="name" item-value="id" :no-data-text="tt('No accounts available')"
                              :items="otherAccountOptions" v-model="check.otherAccountId"
                              v-if="check.kind === 'deposit' || check.kind === 'withdrawal'" />
                </template>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn variant="tonal" :loading="submitting && !suggestion" :disabled="!canCompare || submitting" @click="compare" v-if="!suggestion">{{ tt('Compare') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canConfirm || submitting" @click="confirmCheck" v-else>{{ tt('Confirm') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useSaveJarCheck } from '@/views/base/finance/save/jarCheck.ts';
import { useDesktopSaveUi } from './ui.ts';

import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, submitting, checkBox, check, suggestion, otherAccountOptions, canCompare, canConfirm, checkKindLabel, formatSignedCents, compare, confirmCheck, onValueInput, open } = useSaveJarCheck(ui, emit);

const value = computed<number>({
    get: () => parseAmountTextToCents(check.value.valueText) ?? 0,
    set: cents => onValueInput((cents / 100).toFixed(2).replace('.', ','))
});

defineExpose({ open });
</script>
