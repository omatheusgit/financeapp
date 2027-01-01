<template>
    <f7-popup class="investment-detail" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <!-- drawn again per type: the title is only placed clear of the button when the bar is made -->
            <f7-navbar :key="holding?.type">
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="holding ? tt(getInvestmentType(holding.type).name) : ''"></f7-nav-title>
            </f7-navbar>
            <template v-if="holding">
                <f7-block strong inset>
                    <div class="investment-heading">
                        <strong class="investment-detail-name">{{ holding.name }}</strong>
                        <explain-tip no-tour :key="holding.type" :title="tt(getInvestmentType(holding.type).name)" :text="tt(getInvestmentType(holding.type).tip)" />
                    </div>
                    <div class="investment-label">{{ describe(holding) }}</div>
                    <div class="investment-total margin-top-half">{{ formatCents(holding.value, holding.currency) }}</div>
                    <div class="investment-label">{{ tt(isAvailable(holding) ? 'investments.available' : 'investments.locked') }}</div>
                    <div class="investment-stats">
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.invested') }}</div>
                            <div class="investment-figure">{{ formatCents(holding.invested, holding.currency) }}</div>
                        </div>
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.result') }}</div>
                            <div class="investment-figure" :class="{ 'finance-text-over': holding.result < 0 }">{{ formatResult(holding.result, holding.currency) }}</div>
                        </div>
                    </div>
                    <div class="investment-stats investment-quotas" v-if="holding.quantityMicro">
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.quotas') }}</div>
                            <div class="investment-figure">{{ formatQuantityMicro(holding.quantityMicro) }}</div>
                        </div>
                        <div class="investment-stat">
                            <div class="investment-label">{{ tt('investments.quotaPrice') }}</div>
                            <div class="investment-figure">{{ holding.averagePrice ? formatCents(holding.averagePrice, holding.currency) : '-' }}</div>
                        </div>
                    </div>
                    <div class="investment-note" v-else-if="getInvestmentType(holding.type).quantity && (holding.value || holding.invested)">{{ tt('investments.unknownQuantity') }}</div>
                    <div class="investment-note">{{ tt('investments.checkedOn', { date: formatDate(holding.valueUnixTime) }) }}</div>
                    <div class="investment-note" v-if="!holding.investedKnown">{{ tt('investments.countedFrom', { date: formatDate(holding.createdUnixTime) }) }}</div>
                </f7-block>
                <f7-block class="investment-actions">
                    <f7-button role="button" fill round large @click="act('deposit')">{{ tt('investments.deposit') }}</f7-button>
                    <f7-button role="button" tonal round large :class="{ disabled: !canRedeem(holding) }" :aria-disabled="!canRedeem(holding)"
                               @click="act('redeem')">{{ tt('investments.redeem') }}</f7-button>
                    <f7-button role="button" tonal round large @click="act('value')">{{ tt('investments.confirmValue') }}</f7-button>
                    <f7-button role="button" tonal round large @click="leave(target => emit('dividend', target))">{{ tt('investments.dividends.fromHolding') }}</f7-button>
                    <f7-button role="button" tonal round large @click="leave(target => emit('edit', target))">{{ tt('Edit') }}</f7-button>
                    <f7-button role="button" round large color="red" @click="leave(target => emit('remove', target))">{{ tt('Delete') }}</f7-button>
                </f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { ref } from 'vue';

import type { InvestmentMoneyKind } from '@/views/base/finance/investments/money.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { canRedeem, formatQuantityMicro, getInvestmentType } from '@/lib/finance/investments.ts';

defineProps<{
    describe: (holding: InvestmentResponse) => string;
    formatResult: (cents: number, currency: string) => string;
    isAvailable: (holding: InvestmentResponse) => boolean;
}>();
const emit = defineEmits<{
    money: [kind: InvestmentMoneyKind, holding: InvestmentResponse];
    dividend: [holding: InvestmentResponse];
    edit: [holding: InvestmentResponse];
    remove: [holding: InvestmentResponse];
}>();

const { tt, formatCents, formatDate } = useMobileSaveUi();

const opened = ref<boolean>(false);
// kept while the popup slides away
const holding = ref<InvestmentResponse | null>(null);

// Each action has its own popup; this one gives way to it.
function leave(next: (target: InvestmentResponse) => void): void {
    opened.value = false;

    if (holding.value) {
        next(holding.value);
    }
}

function act(kind: InvestmentMoneyKind): void {
    leave(target => emit('money', kind, target));
}

function open(value: InvestmentResponse): void {
    holding.value = value;
    opened.value = true;
}

defineExpose({ open });
</script>

<style>
.investment-detail-name {
    font-size: 17px;
    overflow-wrap: anywhere;
}

/* two boxes side by side on a 360px phone */
.investment-detail .investment-stat {
    flex-basis: 100px;
}

.investment-actions {
    display: flex;
    flex-direction: column;
    gap: 8px;
}
</style>
