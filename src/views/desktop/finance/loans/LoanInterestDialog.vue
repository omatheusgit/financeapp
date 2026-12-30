<template>
    <v-dialog width="480" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.moreInterest') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <amount-input :label="tt('loan.interestValue')" :currency="ui.defaultCurrency.value" :show-currency="true"
                              :persistent-placeholder="true" v-model="cents" />
                <div class="d-flex flex-wrap ga-2 my-3">
                    <v-btn variant="tonal" color="primary" rounded="pill" :key="percent" v-for="percent in LOAN_INTEREST_SHORTCUTS"
                           @click="addPercent(percent)">{{ tt('format.misc.loanPlusPercent', { percent }) }}</v-btn>
                </div>
                <div class="text-medium-emphasis">{{ tt('loan.newTotal') }}</div>
                <div class="save-value">{{ formatCents(loan.totalAmount + amount) }}</div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="submitting || amount <= 0" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useLoanUi } from './ui.ts';
import { useCentsModel } from '../save/ui.ts';
import { LOAN_INTEREST_SHORTCUTS, useLoanInterest } from '@/views/base/finance/loans/loanInterest.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt, formatCents } = ui;
const { opened, submitting, loan, amountText, amount, open, addPercent, submit } = useLoanInterest(ui, emit);
const cents = useCentsModel(amountText);

defineExpose({ open });
</script>
