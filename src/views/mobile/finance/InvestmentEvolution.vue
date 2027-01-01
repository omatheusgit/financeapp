<template>
    <div class="investment-evolution" v-if="visible">
        <div class="card evolution-chart-card">
            <div class="card-content card-content-padding">
                <div class="investment-heading">
                    <strong data-tour="investment-evolution">{{ tt('investments.evolution.title') }}</strong>
                    <explain-tip :title="tt('investments.evolution.title')" :text="tt('investments.evolution.help')" />
                </div>

                <template v-if="monthsWithNumbers && selected">
                    <!-- the amounts of one month, which is also the legend of the bars -->
                    <div class="evolution-selected" aria-live="polite">
                        <strong>{{ formatEvolutionMonth(selected.month) }}</strong>
                        <div class="evolution-amount">
                            <span class="evolution-key evolution-key-value"></span>
                            <span>{{ tt('investments.evolution.value') }}</span>
                            <strong>{{ amountText(selected.value) }}</strong>
                        </div>
                        <div class="evolution-amount">
                            <span class="evolution-key evolution-key-invested"></span>
                            <span>{{ tt('investments.evolution.invested') }}</span>
                            <strong>{{ amountText(selected.invested) }}</strong>
                        </div>
                    </div>

                    <div class="investment-label evolution-highest">{{ format(chart.highest) }}</div>
                    <div class="evolution-chart" role="group" :aria-label="tt('investments.evolution.chartLabel')">
                        <button type="button" class="evolution-month" :key="bar.month" v-for="(bar, index) in chart.bars"
                                :class="{ 'evolution-month-selected': bar.month === selected.month }"
                                :aria-pressed="bar.month === selected.month" :aria-label="monthText(index)"
                                @click="selectedMonth = bar.month">
                            <span class="evolution-bars">
                                <span class="evolution-bar evolution-key-value" :style="{ height: `${bar.value}%` }" v-if="bar.value !== null"></span>
                                <span class="evolution-bar evolution-key-invested" :style="{ height: `${bar.invested}%` }" v-if="bar.invested !== null"></span>
                            </span>
                            <span class="evolution-axis">{{ bar.labelled ? formatEvolutionMonth(bar.month) : '' }}</span>
                        </button>
                    </div>
                    <div class="investment-note">{{ tt(monthsWithNumbers === 1 ? 'investments.evolution.oneMonth' : 'investments.evolution.tapMonth') }}</div>
                    <div class="investment-note evolution-gap" :key="text" v-for="text in gapTexts">{{ text }}</div>

                    <f7-button role="button" tonal round large class="margin-top-half"
                               :aria-expanded="showNumbers" @click="showNumbers = !showNumbers">
                        {{ tt(showNumbers ? 'investments.evolution.hideNumbers' : 'investments.evolution.showNumbers') }}
                    </f7-button>
                    <!-- one block per month: three columns of amounts do not fit a narrow phone -->
                    <div class="evolution-table" v-if="showNumbers">
                        <div class="evolution-table-row" :key="row.month" v-for="row in months">
                            <strong>{{ formatEvolutionMonth(row.month) }}</strong>
                            <div class="evolution-amount">
                                <span>{{ tt('investments.evolution.value') }}</span>
                                <strong>{{ amountText(row.value) }}</strong>
                            </div>
                            <div class="evolution-amount">
                                <span>{{ tt('investments.evolution.invested') }}</span>
                                <strong>{{ amountText(row.invested) }}</strong>
                            </div>
                        </div>
                    </div>
                </template>
                <div class="investment-note" v-else>{{ tt('investments.evolution.noData') }}</div>

                <div class="investment-note evolution-accounts" v-if="accountTexts.length">
                    <strong>{{ tt('investments.evolution.counted') }}</strong>
                    <div :key="index" v-for="(text, index) in accountTexts">{{ text }}</div>
                </div>
                <div class="investment-note" v-if="skippedCurrencies.length">{{ tt('investments.evolution.otherCurrencies') }}</div>
            </div>
        </div>

        <div class="card evolution-compare" v-if="today">
            <div class="card-content card-content-padding">
                <div class="investment-heading">
                    <strong>{{ tt('investments.evolution.compareTitle') }}</strong>
                    <explain-tip :title="tt('investments.evolution.compareTitle')" :text="tt('investments.evolution.compareHelp')" />
                </div>

                <div class="evolution-row">
                    <div class="investment-label">{{ tt('investments.evolution.value') }}</div>
                    <div class="investment-figure evolution-money">{{ moneyToday }}</div>
                </div>
                <div class="evolution-row" :class="`evolution-${row.key}`" :key="row.key" v-for="row in rows">
                    <div class="investment-label">{{ row.name }}</div>
                    <div class="investment-figure">{{ row.amount }}</div>
                    <div>{{ row.detail }}</div>
                </div>

                <p class="evolution-sentence" v-if="sentence">{{ sentence }}</p>
                <div class="investment-note" v-if="today.ipcaPartial">{{ tt('investments.evolution.partial') }}</div>
                <div class="investment-note" v-if="ratesThrough">{{ ratesThrough }}</div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { computed, onMounted, ref } from 'vue';

import { formatEvolutionMonth, toEvolutionBars, useEvolution } from '@/views/base/finance/investments/evolution.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const ui = useMobileSaveUi();
const { tt } = ui;
const { visible, months, monthsWithNumbers, today, moneyToday, rows, sentence, gapTexts, accountTexts, skippedCurrencies, ratesThrough, format, reload } = useEvolution(ui);

const showNumbers = ref<boolean>(false);
const selectedMonth = ref<string>('');

const chart = computed(() => toEvolutionBars(months.value));
// today's month until another one is tapped
const selected = computed(() => months.value.find(row => row.month === selectedMonth.value) ?? months.value[months.value.length - 1]);

function amountText(cents: number | null): string {
    return cents === null ? tt('investments.evolution.noNumbers') : format(cents);
}

function monthText(index: number): string {
    const row = months.value[index]!;

    return `${formatEvolutionMonth(row.month)}. ${tt('investments.evolution.value')}: ${amountText(row.value)}. ${tt('investments.evolution.invested')}: ${amountText(row.invested)}`;
}

defineExpose({ reload });

onMounted(() => {
    reload();
});
</script>

<style>
.evolution-selected {
    margin-top: 8px;
}

.evolution-amount {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0 8px;
    font-variant-numeric: tabular-nums;
}

.evolution-amount strong {
    margin-left: auto;
}

.evolution-key {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 3px;
}

/* the two series of the computer chart, light and dark (lib/ui/chart.ts) */
.evolution-key-value {
    background: #2f4cc0;
}

.evolution-key-invested {
    background: #a9b2d8;
}

.dark .evolution-key-value {
    background: var(--ebk-dark-bar);
}

.dark .evolution-key-invested {
    background: var(--ebk-dark-chart-out);
}

.evolution-highest {
    margin-top: 12px;
    padding-bottom: 2px;
    border-bottom: 1px dashed var(--f7-list-item-border-color);
}

.evolution-chart {
    display: flex;
    padding: 0 4px;
}

.evolution-chart .evolution-month {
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

.evolution-chart .evolution-month-selected {
    background: rgba(var(--f7-theme-color-rgb), 0.14);
}

.evolution-bars {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    gap: 1px;
    width: 100%;
    height: 140px;
    border-bottom: 1px solid var(--f7-list-item-border-color);
}

.evolution-bar {
    width: 40%;
    max-width: 14px;
    border-radius: 3px 3px 0 0;
}

.evolution-axis {
    height: 18px;
    font-size: 11px;
    line-height: 18px;
    white-space: nowrap;
}

.evolution-table-row {
    padding: 8px 0;
    border-bottom: 1px solid var(--f7-list-item-border-color);
}

.evolution-accounts {
    margin-top: 16px;
}

.evolution-row {
    margin-top: 12px;
}

.evolution-sentence {
    font-weight: 700;
    margin-bottom: 0;
}
</style>
