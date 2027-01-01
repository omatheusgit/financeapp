<template>
    <f7-block class="text-align-center" v-if="loading && !data"><f7-preloader /></f7-block>

    <div class="card dividends-none" v-else-if="data && !holdings.length && !dividends.length">
        <div class="card-content card-content-padding">{{ tt('investments.dividends.noHoldings') }}</div>
    </div>

    <template v-else-if="data">
        <div class="card dividend-totals">
            <div class="card-content card-content-padding">
                <div class="text-color-gray">{{ tt('investments.dividends.yearTotal') }}</div>
                <div class="investment-total">{{ format(data.yearTotal) }}</div>
                <div class="investment-stats">
                    <div class="investment-stat dividend-average">
                        <div class="investment-label">{{ tt('investments.dividends.yearAverage') }}</div>
                        <div class="investment-figure">{{ format(data.yearAverage) }}</div>
                    </div>
                    <div class="investment-stat dividend-expected">
                        <div class="investment-label">{{ tt('investments.dividends.expectedTotal') }}</div>
                        <div class="investment-figure">{{ format(data.expectedTotal) }}</div>
                    </div>
                </div>
                <f7-button role="button" fill round large class="margin-top-half" v-if="holdings.length" @click="form?.open()">{{ tt('investments.dividends.add') }}</f7-button>
                <div class="investment-note" v-else>{{ tt('investments.dividends.noHoldings') }}</div>
                <div class="investment-note" v-if="skippedCurrencies.length">{{ tt('investments.dividends.otherCurrencies') }}</div>
            </div>
        </div>

        <div class="card dividend-months">
            <div class="card-content card-content-padding">
                <strong>{{ tt('investments.dividends.perMonth') }}</strong>
                <div class="investment-label margin-top-half">{{ format(chart.highest) }}</div>
                <div class="dividend-chart" role="group" :aria-label="tt('investments.dividends.chartLabel')">
                    <button type="button" class="dividend-month" :key="bar.month" v-for="bar in chart.bars"
                            :class="{ 'dividend-month-selected': bar.month === selected?.month }" :aria-pressed="bar.month === selected?.month"
                            :aria-label="`${formatEvolutionMonth(bar.month)}: ${format(bar.total)}`" @click="selectedMonth = bar.month">
                        <span class="dividend-column"><span class="dividend-bar" :style="{ height: `${bar.height}%` }"></span></span>
                        <span class="dividend-axis">{{ bar.labelled ? formatEvolutionMonth(bar.month) : '' }}</span>
                    </button>
                </div>
                <div class="investment-note" aria-live="polite" v-if="selected">{{ formatEvolutionMonth(selected.month) }}: <strong>{{ format(selected.total) }}</strong></div>
            </div>
        </div>

        <div class="card" v-if="!dividends.length">
            <div class="card-content card-content-padding">
                <EmptyState class="finance-empty-state" illustration="wallet" :title="tt('investments.dividends.empty')" :hint="tt('investments.dividends.emptyHint')" />
            </div>
        </div>

        <div class="card dividend-expected-list" v-if="agenda.expected.length">
            <div class="card-content card-content-padding">
                <strong>{{ tt('investments.dividends.expected') }}</strong>
                <div class="dividend-row" :key="item.id" v-for="item in agenda.expected">
                    <div class="dividend-line">
                        <strong class="dividend-name">{{ holdingName(item) }}</strong>
                        <strong class="dividend-amount">{{ format(item.amount, item.currency) }}</strong>
                    </div>
                    <div class="investment-label">{{ describe(item) }}</div>
                    <div class="dividend-actions">
                        <f7-button role="button" fill round @click="form?.openExpected('receive', item)">{{ tt('investments.dividends.receive') }}</f7-button>
                        <f7-button role="button" tonal round @click="form?.openExpected('edit', item)">{{ tt('Edit') }}</f7-button>
                        <f7-button role="button" round color="red" @click="removal?.open(item)">{{ tt('Delete') }}</f7-button>
                    </div>
                </div>
            </div>
        </div>

        <div class="card dividend-received-list" v-if="agenda.received.length">
            <div class="card-content card-content-padding">
                <strong>{{ tt('investments.dividends.received') }}</strong>
                <template :key="group.month" v-for="group in agenda.received">
                    <div class="investment-label dividend-group">{{ formatEvolutionMonth(group.month) }}</div>
                    <div class="dividend-row" :key="item.id" v-for="item in group.dividends">
                        <div class="dividend-line">
                            <strong class="dividend-name">{{ holdingName(item) }}</strong>
                            <strong class="dividend-amount">{{ format(item.amount, item.currency) }}</strong>
                        </div>
                        <div class="dividend-line">
                            <span class="investment-label dividend-name">{{ describe(item) }}</span>
                            <f7-button role="button" round color="red" class="dividend-remove" @click="removal?.open(item)">{{ tt('Delete') }}</f7-button>
                        </div>
                    </div>
                </template>
            </div>
        </div>
    </template>

    <investment-dividend-popup ref="form" :holdings="holdings" @changed="changed()" />
    <investment-dividend-delete-popup ref="removal" @changed="changed()" />
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import InvestmentDividendPopup from './InvestmentDividendPopup.vue';
import InvestmentDividendDeletePopup from './InvestmentDividendDeletePopup.vue';

import { computed, onMounted, ref, useTemplateRef } from 'vue';

import { useDividends } from '@/views/base/finance/investments/dividends.ts';
import { formatEvolutionMonth } from '@/views/base/finance/investments/evolution.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';

defineProps<{ holdings: InvestmentResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useMobileSaveUi();
const { tt } = ui;
const { loading, data, dividends, agenda, chart, skippedCurrencies, format, holdingName, describe, reload } = useDividends(ui);

const form = useTemplateRef<InstanceType<typeof InvestmentDividendPopup>>('form');
const removal = useTemplateRef<InstanceType<typeof InvestmentDividendDeletePopup>>('removal');

const selectedMonth = ref<string>('');
// the current month until another one is tapped
const selected = computed(() => chart.value.bars.find(bar => bar.month === selectedMonth.value) ?? chart.value.bars[chart.value.bars.length - 1]);

function changed(): void {
    reload();
    emit('changed');
}

defineExpose({ reload });

onMounted(() => {
    reload();
});
</script>

<style>
.dividend-chart {
    display: flex;
    padding: 0 4px;
}

.dividend-chart .dividend-month {
    display: flex;
    flex: 1 1 0;
    flex-direction: column;
    align-items: center;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
    border-radius: 6px;
    background: none;
    color: var(--f7-list-item-footer-text-color);
    font: inherit;
}

.dividend-chart .dividend-month-selected {
    background: rgba(var(--f7-theme-color-rgb), 0.14);
}

.dividend-column {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    width: 100%;
    height: 110px;
    border-bottom: 1px solid var(--f7-list-item-border-color);
}

.dividend-bar {
    width: 60%;
    max-width: 18px;
    border-radius: 3px 3px 0 0;
    background: var(--f7-theme-color);
}

.dividend-axis {
    height: 18px;
    font-size: 11px;
    line-height: 18px;
    white-space: nowrap;
}

.dividend-group {
    margin-top: 12px;
    font-weight: 700;
}

.dividend-row {
    padding: 10px 0;
    border-bottom: 1px solid var(--f7-list-item-border-color);
}

.dividend-row:last-child {
    border-bottom: 0;
}

.dividend-line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
}

.dividend-name {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
}

.dividend-amount {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
}

.dividend-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
}

.dividend-actions .button,
.dividend-line .dividend-remove {
    flex: none;
    min-height: 44px;
    height: auto;
    padding: 0 16px;
}
</style>
