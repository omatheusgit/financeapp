<template>
    <!-- a message to copy; the app sends nothing -->
    <v-dialog width="520" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('loan.charge') }}</template>
            <template #subtitle>{{ tt('loan.chargeHint') }}</template>
            <v-card-text>
                <v-textarea auto-grow rows="3" :label="tt('loan.message')" v-model="message" />
            </v-card-text>
            <v-card-actions class="justify-end">
                <!-- the copy helper needs a container inside the dialog, which traps focus -->
                <div ref="actions">
                    <v-btn variant="text" @click="opened = false">{{ tt('Close') }}</v-btn>
                    <v-btn color="primary" variant="flat" :prepend-icon="mdiContentCopy" @click="copy">{{ tt('Copy') }}</v-btn>
                </div>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref, useTemplateRef } from 'vue';

import { useLoanUi } from './ui.ts';

import { getNextInstallment } from '@/lib/finance/loans.ts';
import { copyTextToClipboard } from '@/lib/ui/common.ts';
import type { Loan } from '@/models/finance_loans.ts';

import { mdiContentCopy } from '@mdi/js';

const { tt, formatCents, formatDueDate, showToast } = useLoanUi();

const opened = ref<boolean>(false);
const message = ref<string>('');
const actions = useTemplateRef<HTMLElement>('actions');

function open(loan: Loan): void {
    const next = getNextInstallment(loan);
    const amount = formatCents(next ? next.amount - next.paidAmount : loan.remainingAmount);
    const hello = loan.person ? tt('format.misc.loanHelloName', { name: loan.person }) : tt('loan.hello');
    const what = loan.count > 1 && next
        ? tt('format.misc.loanChargeInstallment', { number: next.number, count: loan.count, amount })
        : tt('format.misc.loanChargeAll', { amount });
    const date = next?.dueDate ? tt('format.misc.loanChargeDate', { date: formatDueDate(next.dueDate) }) : '';

    message.value = `${hello} ${what}${date}.`;
    opened.value = true;
}

function copy(): void {
    copyTextToClipboard(message.value, actions.value);
    showToast(tt('loan.copied'));
    opened.value = false;
}

defineExpose({ open });
</script>
