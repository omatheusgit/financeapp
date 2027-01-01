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
                <f7-block strong inset class="investment-unknown" v-if="unknownQuantity">{{ tt('investments.unknownQuantity') }}</f7-block>
                <f7-list strong inset dividers>
                    <template v-if="trade">
                        <f7-list-input type="text" inputmode="decimal" :label="tt(kind === 'deposit' ? 'investments.quantityBought' : 'investments.quantitySold')"
                                       :info="kind === 'redeem' ? tt('investments.youHave', { quantity: heldText }) : ''"
                                       :error-message="quantityErrorText" :error-message-force="!!quantityErrorText"
                                       :value="quantityText" @input="quantityText = $event.target.value" />
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="tt('investments.pricePerQuota')"
                                       :error-message="priceErrorText" :error-message-force="!!priceErrorText"
                                       :value="priceText" @input="priceText = $event.target.value" />
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="tt('investments.fees')" v-if="kind === 'deposit'"
                                       :error-message="feesErrorText" :error-message-force="!!feesErrorText"
                                       :value="feesText" @input="feesText = $event.target.value" />
                        <f7-list-item class="investment-trade-total" :title="tt(kind === 'deposit' ? 'investments.totalPaid' : 'investments.totalReceived')">
                            <template #after><strong>{{ total === null ? '-' : formatCents(total, currency) }}</strong></template>
                            <template #footer v-if="errorText"><span class="finance-text-over">{{ errorText }}</span></template>
                        </f7-list-item>
                    </template>
                    <template v-else>
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" v-if="byPrice" :label="tt('investments.priceToday')"
                                       :info="tt('investments.priceTodayHint', { quantity: heldText })"
                                       :error-message="priceErrorText" :error-message-force="!!priceErrorText"
                                       :value="priceText" @input="setPrice($event.target.value)" />
                        <f7-list-input type="text" inputmode="decimal" placeholder="0,00" :label="amountLabel"
                                       :error-message="errorText" :error-message-force="!!errorText"
                                       :value="amountText" @input="setAmount($event.target.value)" />
                    </template>
                    <template v-if="kind !== 'value'">
                        <f7-list-input type="select" :label="tt(kind === 'deposit' ? 'investments.from' : 'investments.to')"
                                       :value="otherAccountId" @change="otherAccountId = $event.target.value">
                            <option :key="account.id" :value="account.id" v-for="account in others">{{ account.name }}</option>
                        </f7-list-input>
                        <f7-list-input type="date" :label="tt('investments.moveDate')" :max="today"
                                       :value="date" @input="date = $event.target.value" />
                    </template>
                </f7-list>
                <f7-block class="text-color-gray" v-if="trade">{{ tt('investments.priceSetsValue') }}</f7-block>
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
    unknownQuantity, trade, byPrice, heldText, quantityText, priceText, feesText,
    quantityErrorText, priceErrorText, feesErrorText, total,
    open, setPrice, setAmount, submit
} = useInvestmentMoney(ui, emit, { quotas: true });

const today = todayDate();

defineExpose({ open });
</script>

<style>
.investment-trade-total .item-after {
    color: var(--f7-text-color);
}
</style>
