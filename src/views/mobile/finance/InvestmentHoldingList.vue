<template>
    <div class="holding-list">
        <button type="button" class="holding-row" :key="holding.accountId" @click="emit('select', holding)" v-for="holding in holdings">
            <span class="holding-mark" :style="{ background: `#${getInvestmentType(holding.type).color}` }"></span>
            <span class="holding-text">
                <strong>{{ holding.name }}</strong>
                <span class="investment-label">{{ describe(holding) }}</span>
                <span class="investment-label holding-quotas" v-if="holding.quantityMicro">{{ describeQuantity(holding) }}</span>
            </span>
            <span class="holding-values">
                <strong>{{ formatCents(holding.value, holding.currency) }}</strong>
                <span :class="holding.result < 0 ? 'finance-text-over' : 'investment-label'">{{ formatResult(holding.result, holding.currency) }}</span>
                <span class="investment-label">{{ tt(isAvailable(holding) ? 'investments.available' : 'investments.locked') }}</span>
            </span>
        </button>
    </div>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { getInvestmentType } from '@/lib/finance/investments.ts';

defineProps<{
    holdings: InvestmentResponse[];
    describe: (holding: InvestmentResponse) => string;
    describeQuantity: (holding: InvestmentResponse) => string;
    formatCents: (cents: number, currency?: string) => string;
    formatResult: (cents: number, currency: string) => string;
    isAvailable: (holding: InvestmentResponse) => boolean;
}>();
const emit = defineEmits<{ select: [holding: InvestmentResponse] }>();

const { tt } = useI18n();
</script>

<style>
.holding-row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 60px;
    padding: 10px 0;
    border: 0;
    border-bottom: 1px solid var(--f7-list-border-color);
    background: transparent;
    color: var(--f7-text-color);
    font: inherit;
    text-align: start;
    cursor: pointer;
}

.holding-row:last-child {
    border-bottom: 0;
}

.holding-mark {
    flex: none;
    width: 10px;
    height: 40px;
    border-radius: 6px;
}

.holding-text,
.holding-values {
    display: flex;
    flex-direction: column;
    line-height: 18px;
}

.holding-text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
}

.holding-values {
    flex: none;
    align-items: flex-end;
    white-space: nowrap;
    font-size: 13px;
}

.holding-values strong {
    font-size: 15px;
}
</style>
