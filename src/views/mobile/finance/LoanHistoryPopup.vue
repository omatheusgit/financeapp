<template>
    <f7-popup class="loan-history" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page v-if="loan">
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('save.history')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ loan.person || tt('loan.noName') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-item :key="index" :title="row.title" :footer="row.subtitle" :after="formatCents(row.amount)" v-for="(row, index) in rows" />
            </f7-list>
            <f7-block-title>{{ tt('loan.installments') }}</f7-block-title>
            <f7-list strong inset dividers>
                <f7-list-item :key="item.number" :title="`${tt('loan.installment')} ${item.number}/${loan.count}`"
                              :footer="[item.dueDate ? formatDateString(item.dueDate) : '', tt(`loan.installmentState.${item.state}`)].filter(Boolean).join(' · ')"
                              :after="formatCents(item.amount)" v-for="item in loan.installments" />
            </f7-list>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanHistory } from '@/views/base/finance/loans/loanHistory.ts';

const ui = useMobileLoanUi();
const { tt, formatCents, formatDateString } = ui;
const { opened, loan, rows, open } = useLoanHistory(ui);

defineExpose({ open });
</script>
