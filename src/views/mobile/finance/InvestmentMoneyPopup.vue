<template>
    <f7-popup class="investment-money" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="title"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <template v-if="holding">
                <f7-block class="text-color-gray">{{ holding.name }} · {{ formatCents(holding.value, currency) }}</f7-block>
                <f7-list strong inset dividers>
                    <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="amountLabel"
                                   :error-message="errorText" :error-message-force="!!errorText"
                                   :value="amountText" @input="amountText = $event.target.value" />
                    <template v-if="kind !== 'value'">
                        <f7-list-input type="select" :label="tt(kind === 'deposit' ? 'investments.from' : 'investments.to')"
                                       :value="otherAccountId" @change="otherAccountId = $event.target.value">
                            <option :key="account.id" :value="account.id" v-for="account in others">{{ account.name }}</option>
                        </f7-list-input>
                        <f7-list-input type="date" :label="tt('investments.moveDate')" :max="today"
                                       :value="date" @input="date = $event.target.value" />
                    </template>
                </f7-list>
                <f7-list strong inset v-if="difference !== null">
                    <f7-list-item :title="tt('investments.difference')"
                                  :footer="tt(difference === 0 ? 'investments.noChange' : difference > 0 ? 'investments.gain' : 'investments.loss')">
                        <template #after><span :class="{ 'finance-text-over': difference < 0 }">{{ (difference > 0 ? '+' : '') + formatCents(difference, currency) }}</span></template>
                    </f7-list-item>
                </f7-list>
                <f7-block class="text-color-gray">{{ tt('investments.notIncome') }}</f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useInvestmentMoney } from '@/views/base/finance/investments/money.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import { todayDate } from '@/lib/finance/save.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt, formatCents } = ui;

const {
    title, amountLabel, others, errorText,
    opened, submitting, kind, holding, amountText, otherAccountId, date, currency, difference, canSubmit,
    open, submit
} = useInvestmentMoney(ui, emit);

const today = todayDate();

defineExpose({ open });
</script>
