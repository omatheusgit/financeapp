<template>
    <f7-popup class="loan-interest" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page v-if="loan">
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('loan.moreInterest')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: submitting || amount <= 0 }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ loan.person || tt('loan.noName') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" :label="tt('loan.interestValue')" placeholder="0,00"
                               :value="amountText" @input="amountText = $event.target.value" />
            </f7-list>
            <f7-block class="margin-vertical-half">
                <div class="save-actions">
                    <f7-button role="button" tonal round :key="percent" @click="addPercent(percent)"
                               v-for="percent in LOAN_INTEREST_SHORTCUTS">{{ tt('format.misc.loanPlusPercent', { percent }) }}</f7-button>
                </div>
            </f7-block>
            <f7-block>
                <div class="text-color-gray">{{ tt('loan.newTotal') }}</div>
                <div class="save-value">{{ formatCents(loan.totalAmount + amount) }}</div>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useMobileLoanUi } from './financePageHelpers.ts';
import { LOAN_INTEREST_SHORTCUTS, useLoanInterest } from '@/views/base/finance/loans/loanInterest.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileLoanUi();
const { tt, formatCents } = ui;
const { opened, submitting, loan, amountText, amount, open, addPercent, submit } = useLoanInterest(ui, emit);

defineExpose({ open });
</script>
