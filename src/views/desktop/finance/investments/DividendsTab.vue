<template>
    <v-skeleton-loader type="card, list-item-two-line@3" :loading="true" v-if="loading && !data" />

    <v-card class="dividends-none" v-else-if="data && !holdings.length && !dividends.length">
        <v-card-text>{{ tt('investments.dividends.noHoldings') }}</v-card-text>
    </v-card>

    <template v-else-if="data">
        <v-row class="match-height">
            <v-col cols="12" md="5">
                <v-card class="h-100 dividend-totals">
                    <v-card-text>
                        <div class="text-medium-emphasis">{{ tt('investments.dividends.yearTotal') }}</div>
                        <div class="investment-total">{{ format(data.yearTotal) }}</div>
                        <div class="d-flex flex-wrap ga-3 mt-3">
                            <v-sheet class="investment-stat dividend-average">
                                <div class="text-caption text-medium-emphasis">{{ tt('investments.dividends.yearAverage') }}</div>
                                <div class="investment-figure">{{ format(data.yearAverage) }}</div>
                            </v-sheet>
                            <v-sheet class="investment-stat dividend-expected">
                                <div class="text-caption text-medium-emphasis">{{ tt('investments.dividends.expectedTotal') }}</div>
                                <div class="investment-figure">{{ format(data.expectedTotal) }}</div>
                            </v-sheet>
                        </div>
                        <v-btn class="mt-4" color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus" :disabled="!holdings.length"
                               @click="form?.open()">{{ tt('investments.dividends.add') }}</v-btn>
                        <div class="text-caption text-medium-emphasis mt-2" v-if="!holdings.length">{{ tt('investments.dividends.noHoldings') }}</div>
                        <div class="text-caption text-medium-emphasis mt-2" v-if="skippedCurrencies.length">{{ tt('investments.dividends.otherCurrencies') }}</div>
                    </v-card-text>
                </v-card>
            </v-col>
            <v-col cols="12" md="7">
                <v-card class="h-100 dividend-months">
                    <v-card-text>
                        <h2 class="text-subtitle-1 mb-2">{{ tt('investments.dividends.perMonth') }}</h2>
                        <div class="text-caption text-medium-emphasis">{{ format(chart.highest) }}</div>
                        <div class="dividend-chart" role="list" :aria-label="tt('investments.dividends.chartLabel')">
                            <div class="dividend-month" role="listitem" :key="bar.month" :aria-label="`${formatEvolutionMonth(bar.month)}: ${format(bar.total)}`"
                                 v-for="bar in chart.bars">
                                <div class="dividend-column">
                                    <div class="dividend-bar" :style="{ height: `${bar.height}%` }"></div>
                                </div>
                                <div class="text-caption text-medium-emphasis dividend-axis">{{ bar.labelled ? formatEvolutionMonth(bar.month) : '' }}</div>
                                <v-tooltip activator="parent" location="top">{{ formatEvolutionMonth(bar.month) }}: {{ format(bar.total) }}</v-tooltip>
                            </div>
                        </div>
                    </v-card-text>
                </v-card>
            </v-col>
        </v-row>

        <v-card class="mt-3" v-if="!dividends.length">
            <v-card-text>
                <EmptyState illustration="wallet" :title="tt('investments.dividends.empty')" :hint="tt('investments.dividends.emptyHint')" />
            </v-card-text>
        </v-card>

        <v-card class="mt-3 dividend-expected-list" v-if="agenda.expected.length">
            <v-card-text>
                <h2 class="text-subtitle-1 mb-1">{{ tt('investments.dividends.expected') }}</h2>
                <div class="dividend-row d-flex align-center flex-wrap ga-3" :key="item.id" v-for="item in agenda.expected">
                    <div class="dividend-text">
                        <strong>{{ holdingName(item) }}</strong>
                        <div class="text-caption text-medium-emphasis">{{ describe(item) }}</div>
                    </div>
                    <strong class="investment-figure">{{ format(item.amount, item.currency) }}</strong>
                    <div class="d-flex ga-1">
                        <v-btn color="primary" variant="tonal" rounded="pill" @click="form?.openExpected('receive', item)">{{ tt('investments.dividends.receive') }}</v-btn>
                        <v-btn variant="text" @click="form?.openExpected('edit', item)">{{ tt('Edit') }}</v-btn>
                        <v-btn color="error" variant="text" @click="removal?.open(item)">{{ tt('Delete') }}</v-btn>
                    </div>
                </div>
            </v-card-text>
        </v-card>

        <v-card class="mt-3 dividend-received-list" v-if="agenda.received.length">
            <v-card-text>
                <h2 class="text-subtitle-1">{{ tt('investments.dividends.received') }}</h2>
                <template :key="group.month" v-for="group in agenda.received">
                    <h3 class="text-subtitle-2 text-medium-emphasis mt-3">{{ formatEvolutionMonth(group.month) }}</h3>
                    <div class="dividend-row d-flex align-center flex-wrap ga-3" :key="item.id" v-for="item in group.dividends">
                        <div class="dividend-text">
                            <strong>{{ holdingName(item) }}</strong>
                            <div class="text-caption text-medium-emphasis">{{ describe(item) }}</div>
                        </div>
                        <strong class="investment-figure">{{ format(item.amount, item.currency) }}</strong>
                        <v-btn color="error" variant="text" @click="removal?.open(item)">{{ tt('Delete') }}</v-btn>
                    </div>
                </template>
            </v-card-text>
        </v-card>
    </template>

    <dividend-form-dialog ref="form" :holdings="holdings" @changed="changed()" />
    <dividend-delete-dialog ref="removal" @changed="changed()" />
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import DividendFormDialog from './DividendFormDialog.vue';
import DividendDeleteDialog from './DividendDeleteDialog.vue';

import { onMounted, useTemplateRef } from 'vue';

import { useDividends } from '@/views/base/finance/investments/dividends.ts';
import { formatEvolutionMonth } from '@/views/base/finance/investments/evolution.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';

import { mdiPlus } from '@mdi/js';

defineProps<{ holdings: InvestmentResponse[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;
const { loading, data, dividends, agenda, chart, skippedCurrencies, format, holdingName, describe, reload } = useDividends(ui);

const form = useTemplateRef<InstanceType<typeof DividendFormDialog>>('form');
const removal = useTemplateRef<InstanceType<typeof DividendDeleteDialog>>('removal');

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
    gap: 4px;
}

.dividend-month {
    flex: 1 1 0;
    min-width: 0;
    text-align: center;
}

.dividend-column {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    height: 120px;
    border-block-end: 1px solid rgba(var(--ebk-border), 0.24);
}

.dividend-bar {
    width: 60%;
    max-width: 28px;
    border-radius: 4px 4px 0 0;
    background: rgb(var(--v-theme-primary));
}

.dividend-axis {
    height: 20px;
    white-space: nowrap;
}

.dividend-row {
    padding-block: 10px;
    border-block-end: 1px solid rgba(var(--ebk-border), 0.12);
}

.dividend-row:last-child {
    border-block-end: 0;
}

.dividend-text {
    flex: 1 1 220px;
    min-width: 0;
    overflow-wrap: anywhere;
}
</style>
