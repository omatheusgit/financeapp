<template>
    <f7-popup class="dividend-form" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="title"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="text-color-gray" v-if="fixedHolding">{{ holdingText }}</f7-block>
            <f7-list strong inset dividers v-if="!fixedHolding">
                <f7-list-input type="select" :label="tt('investments.dividends.holding')"
                               :value="fields.accountId" @change="set('accountId', $event.target.value)">
                    <option value="">-</option>
                    <option :key="item.id" :value="item.id" v-for="item in holdingOptions">{{ item.name }}</option>
                </f7-list-input>
            </f7-list>
            <f7-list strong inset dividers v-if="kind === 'new'">
                <f7-list-item radio :name="statusName" :title="tt('investments.dividends.statusReceived')"
                              :checked="fields.status === 'received'" @change="set('status', 'received')" />
                <f7-list-item radio :name="statusName" :title="tt('investments.dividends.statusExpected')"
                              :checked="fields.status === 'expected'" @change="set('status', 'expected')" />
            </f7-list>
            <f7-list strong inset dividers>
                <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="tt('investments.dividends.amount')"
                               :value="fields.amountText" @input="set('amountText', $event.target.value)" />
                <f7-list-input type="date" :label="tt('investments.dividends.date')" :max="fields.status === 'received' ? today : undefined"
                               :value="fields.date" @input="set('date', $event.target.value)" />
                <f7-list-input type="select" :label="tt(fields.status === 'received' ? 'investments.dividends.to' : 'investments.dividends.toExpected')"
                               :value="fields.toAccountId" @change="set('toAccountId', $event.target.value)">
                    <option :key="account.id" :value="account.id" v-for="account in destinations">{{ account.name }}</option>
                </f7-list-input>
            </f7-list>
            <f7-block class="text-color-gray dividend-note">{{ note }}</f7-block>
            <f7-block strong inset class="finance-text-over dividend-error" role="alert" v-if="errorText">{{ errorText }}</f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useId } from 'vue';

import { useDividendForm } from '@/views/base/finance/investments/dividends.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { todayDate } from '@/lib/finance/save.ts';

const props = defineProps<{ holdings: InvestmentResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt } = ui;

const {
    opened, submitting, kind, fixedHolding, fields, title, holdingText, holdingOptions, destinations,
    errorText, note, canSubmit, set, open, openExpected, submit
} = useDividendForm(ui, () => props.holdings, emit);

const today = todayDate();
// more than one of these popups is mounted at once, and radios with one name share a group
const statusName = `dividend-status-${useId()}`;

defineExpose({ open, openExpected });
</script>
