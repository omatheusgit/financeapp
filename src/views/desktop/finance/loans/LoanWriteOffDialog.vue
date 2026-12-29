<template>
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2" v-if="loan">
            <template #title>{{ tt('loan.writeOffTitle') }}</template>
            <template #subtitle>{{ loan.person || tt('loan.noName') }}</template>
            <v-card-text>
                <p class="mb-2">{{ tt('format.misc.loanGiveUp', { amount: formatCents(loan.remainingAmount) }) }}</p>
                <p class="mb-2" v-if="loan.kind === 'sale'">{{ tt('loan.writeOffSale') }}</p>
                <p class="mb-2" v-else-if="lost > 0">{{ tt('format.misc.loanWriteOffLoan', { amount: formatCents(lost) }) }}</p>
                <p class="mb-2" v-else-if="backed">{{ tt('loan.writeOffInterestOnly') }}</p>
                <p class="mb-2" v-else>{{ tt('loan.writeOffReminder') }}</p>
                <v-select class="mt-4" :label="tt('loan.lossAccount')" item-title="name" item-value="id"
                          :items="accounts" v-model="accountId" v-if="needsAccount" />
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="error" variant="flat" :loading="submitting" :disabled="submitting || (needsAccount && !accountId)"
                       @click="submit">{{ tt('loan.writeOffConfirm') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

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
const accountId = ref<string | null>(null);
let requestKey = '';

// the lent money left an account the app follows
const backed = computed<boolean>(() => !!loan.value && loan.value.kind === 'loan'
    && (loan.value.sourceTransactionId !== '0' || loan.value.sourcePlanId !== '0'));
const lost = computed<number>(() => backed.value && loan.value ? Math.max(loan.value.principalAmount - loan.value.receivedAmount, 0) : 0);
const accounts = computed(() => ui.getAccounts(true));
// the loss is booked where the money left from, unless that was a card or the account is gone
const needsAccount = computed<boolean>(() => lost.value > 0 && !accounts.value.some(account => account.id === loan.value?.sourceAccountId));

function open(target: Loan): void {
    loan.value = target;
    accountId.value = null;
    requestKey = generateRandomUUID();
    opened.value = true;
}

function submit(): void {
    if (!loan.value || submitting.value) {
        return;
    }

    submitting.value = true;
    services.writeOffLoan({ id: loan.value.id, accountId: needsAccount.value ? accountId.value ?? undefined : undefined }, requestKey).then(() => {
        opened.value = false;
        ui.invalidateLedger();
        emit('changed');
    }).catch(error => {
        ui.handleError(error, 'Unable to save the loan');
    }).finally(() => {
        submitting.value = false;
    });
}

defineExpose({ open });
</script>
