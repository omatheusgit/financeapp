<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="checkBox?.name || tt('Update value')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link v-if="!suggestion" :class="{ disabled: !canCompare || submitting }" :text="tt('Compare')" @click="compare"></f7-link>
                    <f7-link v-else :class="{ disabled: !canConfirm || submitting }" :text="tt('Confirm')" @click="confirmCheck"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ tt('savingsCheckHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" :label="tt('Value the bank shows')"
                               :value="check.valueText" @input="onValueInput($event.target.value)" />
            </f7-list>

            <template v-if="suggestion">
                <f7-list strong inset dividers>
                    <f7-list-item :title="tt('In the app')" :after="formatCents(suggestion.recordedBalance, checkBox?.currency)" />
                    <f7-list-item v-if="suggestion.expectedValue !== suggestion.recordedBalance" :title="tt('Expected with yield')"
                                  :after="formatCents(suggestion.expectedValue, checkBox?.currency)" />
                    <f7-list-item :title="tt('Difference')" :after="formatSignedCents(suggestion.difference, checkBox?.currency)" />
                </f7-list>
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('What was it?')"
                                   :value="check.kind" @change="check.kind = $event.target.value">
                        <option :key="kind" :value="kind" v-for="kind in suggestion.allowed">{{ checkKindLabel(kind) }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" v-if="check.kind === 'deposit' || check.kind === 'withdrawal'"
                                   :label="check.kind === 'deposit' ? tt('Money came from') : tt('Money went to')"
                                   :value="check.otherAccountId" @change="check.otherAccountId = $event.target.value">
                        <option value="">-</option>
                        <option :key="account.id" :value="account.id" v-for="account in otherAccountOptions">{{ account.name }}</option>
                    </f7-list-input>
                </f7-list>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { SavingsBoxResponse, SavingsCheckKind, SavingsSuggestionResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';

import { centsToText } from './saveHelpers.ts';

const emit = defineEmits<{ changed: [] }>();

const { tt, showToast, formatCents, handleError } = useMobileFinancePage();
const accountsStore = useAccountsStore();

const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const checkBox = ref<SavingsBoxResponse | null>(null);
const check = ref<{ valueText: string, kind: SavingsCheckKind | '', otherAccountId: string }>({ valueText: '', kind: '', otherAccountId: '' });
const suggestion = ref<SavingsSuggestionResponse | null>(null);

const otherAccountOptions = computed(() => {
    const box = checkBox.value;
    return accountsStore.allVisiblePlainAccounts
        .filter(account => !!box && account.id !== box.accountId && account.currency === box.currency)
        .map(account => ({ id: account.id, name: account.name }));
});

const typedCents = computed<number | null>(() => parseAmountTextToCents(check.value.valueText));
const canCompare = computed<boolean>(() => {
    const v = typedCents.value;
    return !!checkBox.value && v !== null && v >= 0 && v <= TRANSACTION_MAX_AMOUNT;
});
const canConfirm = computed<boolean>(() => {
    const k = check.value.kind;
    if (!suggestion.value || !k || !suggestion.value.allowed.includes(k)) {
        return false;
    }
    return k === 'deposit' || k === 'withdrawal' ? !!check.value.otherAccountId : true;
});

function checkKindLabel(kind: SavingsCheckKind): string {
    switch (kind) {
        case 'yield':
            return tt('It was yield');
        case 'deposit':
            return tt('It was a deposit I did not record');
        case 'withdrawal':
            return tt('It was a withdrawal I did not record');
        default:
            return tt('The value is right');
    }
}

function formatSignedCents(cents: number, currency?: string): string {
    return (cents > 0 ? '+' : '') + formatCents(cents, currency);
}

function open(box: SavingsBoxResponse): void {
    checkBox.value = box;
    check.value = { valueText: centsToText(box.expected) || '0,00', kind: '', otherAccountId: '' };
    suggestion.value = null;
    opened.value = true;
}

function onValueInput(text: string): void {
    check.value.valueText = text;
    suggestion.value = null;
}

function compare(): void {
    const box = checkBox.value;
    const value = typedCents.value;

    if (!canCompare.value || !box || value === null) {
        return;
    }

    submitting.value = true;

    services.checkSavingsBox({ accountId: box.accountId, value }).then(response => {
        const result = response.data?.result ?? null;
        suggestion.value = result;
        check.value.kind = result?.kind ?? '';
        check.value.otherAccountId = '';
    }).catch(error => {
        handleError(error, 'Unable to compare the value');
    }).finally(() => {
        submitting.value = false;
    });
}

function confirmCheck(): void {
    const box = checkBox.value;
    const s = suggestion.value;
    const kind = check.value.kind;

    if (!canConfirm.value || !box || !s || !kind) {
        return;
    }

    submitting.value = true;

    services.confirmSavingsBoxCheck({
        accountId: box.accountId,
        value: s.typedValue,
        recordedBalance: s.recordedBalance,
        kind,
        categoryId: '0',
        otherAccountId: check.value.otherAccountId || '0',
        unixTime: 0
    }).then(() => {
        opened.value = false;
        showToast('Savings box value updated');
        return accountsStore.loadAllAccounts({ force: true }).then(() => emit('changed'), () => emit('changed'));
    }).catch(error => {
        handleError(error, 'Unable to update the value');
    }).finally(() => {
        submitting.value = false;
    });
}

defineExpose({ open });
</script>
