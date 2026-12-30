<template>
    <f7-popup class="loan-receive" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page v-if="loan">
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('loan.receive')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray">{{ loan.person || tt('loan.noName') }}</f7-block>
            <f7-block class="margin-vertical-half">
                <f7-segmented strong>
                    <f7-button class="fiado-tab" role="button" :aria-pressed="mode === option.value" :active="mode === option.value"
                               :key="option.value" @click="mode = option.value" v-for="option in modes">{{ option.title }}</f7-button>
                </f7-segmented>
            </f7-block>
            <f7-block class="margin-vertical-half" v-if="mode === 'installment'">
                <div class="text-color-gray margin-bottom-half">{{ tt('loan.paidUpTo') }}</div>
                <div class="loan-numbers">
                    <f7-button role="button" round class="fiado-button" :fill="upTo === item.number" :tonal="upTo !== item.number"
                               :aria-pressed="upTo === item.number" :key="item.number" @click="upTo = item.number" v-for="item in unpaid">{{ item.number }}</f7-button>
                </div>
            </f7-block>
            <f7-list strong inset dividers v-if="mode === 'other'">
                <f7-list-input type="text" inputmode="decimal" :label="tt('Amount')" placeholder="0,00"
                               :value="otherText" @input="otherText = $event.target.value" />
            </f7-list>
            <f7-block class="margin-vertical-half">
                <div class="save-value" v-if="mode !== 'other'">{{ formatCents(amount) }}</div>
                <div :class="tooMuch ? 'finance-text-over' : 'text-color-gray'">{{ afterText }}</div>
            </f7-block>
            <f7-list strong inset dividers>
                <f7-list-input type="select" :label="tt('loan.intoAccount')" :value="accountId ?? ''" @change="accountId = $event.target.value || null">
                    <option value="">{{ accounts.length ? '-' : tt('No accounts available') }}</option>
                    <option :key="account.id" :value="account.id" v-for="account in accounts">{{ account.name }}</option>
                </f7-list-input>
                <f7-list-input type="date" :label="tt('Date')" :value="date" @input="date = $event.target.value" />
            </f7-list>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanReceive } from '@/views/base/finance/loans/loanReceive.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileLoanUi();
const { tt, formatCents } = ui;
const { opened, loan, mode, modes, upTo, otherText, accountId, date, accounts, unpaid, amount, tooMuch, afterText, canSubmit, open, submit } = useLoanReceive(ui, emit);

defineExpose({ open });
</script>

<style>
.loan-numbers {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(48px, 1fr));
    gap: 8px;
}
</style>
