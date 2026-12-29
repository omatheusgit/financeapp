<template>
    <v-dialog width="560" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.receive') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <v-chip-group mandatory selected-class="text-primary" v-model="mode">
                    <v-chip filter value="installment" v-if="loan.count > 1">{{ tt('loan.installment') }}</v-chip>
                    <v-chip filter value="all">{{ tt('loan.allLeft') }}</v-chip>
                    <v-chip filter value="other">{{ tt('loan.otherValue') }}</v-chip>
                </v-chip-group>
                <div class="mt-2" v-if="mode === 'installment'">
                    <div class="text-medium-emphasis">{{ tt('loan.paidUpTo') }}</div>
                    <v-chip-group mandatory selected-class="text-primary" column v-model="upTo">
                        <v-chip filter :value="item.number" :key="item.number" v-for="item in unpaid">{{ item.number }}</v-chip>
                    </v-chip-group>
                </div>
                <amount-input class="mt-3" :label="tt('Amount')" :currency="currency" :show-currency="true"
                              :persistent-placeholder="true" v-model="other" v-if="mode === 'other'" />
                <div class="save-value my-2" v-else>{{ formatCents(amount) }}</div>
                <div class="mb-4" :class="amount > loan.remainingAmount ? 'text-error' : 'text-medium-emphasis'">
                    {{ amount > loan.remainingAmount
                        ? tt('format.misc.loanAboveOwed', { amount: formatCents(loan.remainingAmount) })
                        : tt('format.misc.loanWillRemain', { amount: formatCents(loan.remainingAmount - amount) }) }}
                </div>
                <v-row>
                    <v-col cols="12" sm="7">
                        <v-select :label="tt('loan.intoAccount')" item-title="name" item-value="id"
                                  :no-data-text="tt('No accounts available')" :items="accounts" v-model="accountId" />
                    </v-col>
                    <v-col cols="12" sm="5">
                        <v-text-field type="date" :label="tt('Date')" v-model="date" />
                    </v-col>
                </v-row>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

import { useLoanUi, todayInputValue, getDayTime } from './ui.ts';

import { getAmountUpTo, getUnpaidInstallments } from '@/lib/finance/loans.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan } from '@/models/finance_loans.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt, formatCents } = ui;

const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const loan = ref<Loan | null>(null);
const mode = ref<'installment' | 'all' | 'other'>('all');
const upTo = ref<number>(1);
const other = ref<number>(0);
const accountId = ref<string | null>(null);
const date = ref<string>('');
let requestKey = '';

const currency = computed<string>(() => ui.defaultCurrency.value);
const accounts = computed(() => ui.getAccounts(true));
const unpaid = computed(() => loan.value ? getUnpaidInstallments(loan.value) : []);
const amount = computed<number>(() => {
    if (!loan.value) {
        return 0;
    }

    if (mode.value === 'installment') {
        return getAmountUpTo(loan.value, upTo.value);
    }

    return mode.value === 'all' ? loan.value.remainingAmount : other.value;
});
const canSubmit = computed<boolean>(() => !submitting.value && !!accountId.value && !!date.value
    && amount.value > 0 && amount.value <= (loan.value?.remainingAmount ?? 0));

function open(target: Loan): void {
    loan.value = target;
    mode.value = target.count > 1 ? 'installment' : 'all';
    upTo.value = getUnpaidInstallments(target)[0]?.number ?? 1;
    other.value = 0;
    accountId.value = (accounts.value.find(account => account.id === target.sourceAccountId) ?? accounts.value[0])?.id ?? null;
    date.value = todayInputValue();
    requestKey = generateRandomUUID();
    opened.value = true;
}

function submit(): void {
    if (!loan.value || !accountId.value || !canSubmit.value) {
        return;
    }

    submitting.value = true;
    services.addLoanPayment({ id: loan.value.id, amount: amount.value, accountId: accountId.value, time: getDayTime(date.value) }, requestKey).then(() => {
        opened.value = false;
        ui.invalidateLedger();
        ui.showToast(tt('loan.receivedToast'));
        emit('changed');
    }).catch(error => {
        ui.handleError(error, 'Unable to save the loan');
    }).finally(() => {
        submitting.value = false;
    });
}

defineExpose({ open });
</script>
