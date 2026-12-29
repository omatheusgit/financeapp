<template>
    <v-dialog width="480" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.moreInterest') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <amount-input :label="tt('loan.interestValue')" :currency="ui.defaultCurrency.value" :show-currency="true"
                              :persistent-placeholder="true" v-model="amount" />
                <div class="d-flex flex-wrap ga-2 my-3">
                    <v-btn variant="tonal" color="primary" rounded="pill" :key="percent" v-for="percent in [5, 10]"
                           @click="amount = Math.round(loan.remainingAmount * percent / 100)">{{ tt('format.misc.loanPlusPercent', { percent }) }}</v-btn>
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
import { ref } from 'vue';

import { useLoanUi } from './ui.ts';

import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan } from '@/models/finance_loans.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt, formatCents } = ui;

const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const loan = ref<Loan | null>(null);
const amount = ref<number>(0);
let requestKey = '';

function open(target: Loan): void {
    loan.value = target;
    amount.value = 0;
    requestKey = generateRandomUUID();
    opened.value = true;
}

function submit(): void {
    if (!loan.value || amount.value <= 0 || submitting.value) {
        return;
    }

    submitting.value = true;
    services.addLoanInterest({ id: loan.value.id, amount: amount.value }, requestKey).then(() => {
        opened.value = false;
        emit('changed');
    }).catch(error => {
        ui.handleError(error, 'Unable to save the loan');
    }).finally(() => {
        submitting.value = false;
    });
}

defineExpose({ open });
</script>
