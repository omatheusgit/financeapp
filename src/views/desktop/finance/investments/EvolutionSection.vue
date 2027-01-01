<template>
    <v-row class="match-height investment-evolution" data-tour="investment-evolution" v-if="visible">
        <v-col cols="12" :md="today ? 7 : 12">
            <v-card class="h-100 evolution-chart-card">
                <v-card-text>
                    <div class="d-flex align-center justify-space-between ga-2 mb-2">
                        <h2 class="text-subtitle-1">{{ tt('investments.evolution.title') }}</h2>
                        <ExplainTip :title="tt('investments.evolution.title')" :text="tt('investments.evolution.help')" />
                    </div>

                    <template v-if="monthsWithNumbers">
                        <v-chart autoresize class="evolution-chart" role="img" :aria-label="tt('investments.evolution.chartLabel')"
                                 :option="chartOptions" :update-options="{ notMerge: true }" />
                        <div class="text-caption text-medium-emphasis" v-if="monthsWithNumbers === 1">{{ tt('investments.evolution.oneMonth') }}</div>
                        <div class="text-caption text-medium-emphasis evolution-gap" :key="text" v-for="text in gapTexts">{{ text }}</div>

                        <v-btn class="mt-2" density="comfortable" variant="text" color="primary" rounded="pill"
                               :aria-expanded="showNumbers" @click="showNumbers = !showNumbers">
                            {{ tt(showNumbers ? 'investments.evolution.hideNumbers' : 'investments.evolution.showNumbers') }}
                        </v-btn>
                        <v-table class="evolution-table" density="compact" v-if="showNumbers">
                            <thead>
                                <tr>
                                    <th>{{ tt('investments.evolution.month') }}</th>
                                    <th class="text-end">{{ tt('investments.evolution.value') }}</th>
                                    <th class="text-end">{{ tt('investments.evolution.invested') }}</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr :key="row.month" v-for="row in months">
                                    <td>{{ formatEvolutionMonth(row.month) }}</td>
                                    <td class="text-end">{{ amountText(row.value) }}</td>
                                    <td class="text-end">{{ amountText(row.invested) }}</td>
                                </tr>
                            </tbody>
                        </v-table>
                    </template>
                    <div class="text-medium-emphasis" v-else>{{ tt('investments.evolution.noData') }}</div>

                    <div class="text-caption text-medium-emphasis mt-3 evolution-accounts" v-if="accountTexts.length">
                        <strong>{{ tt('investments.evolution.counted') }}</strong>
                        <div :key="index" v-for="(text, index) in accountTexts">{{ text }}</div>
                    </div>
                    <div class="text-caption text-medium-emphasis mt-1" v-if="skippedCurrencies.length">{{ tt('investments.evolution.otherCurrencies') }}</div>
                </v-card-text>
            </v-card>
        </v-col>

        <v-col cols="12" md="5" v-if="today">
            <v-card class="h-100 evolution-compare">
                <v-card-text>
                    <div class="d-flex align-center justify-space-between ga-2 mb-3">
                        <h2 class="text-subtitle-1">{{ tt('investments.evolution.compareTitle') }}</h2>
                        <ExplainTip :title="tt('investments.evolution.compareTitle')" :text="tt('investments.evolution.compareHelp')" />
                    </div>

                    <div class="evolution-row">
                        <div class="text-caption text-medium-emphasis">{{ tt('investments.evolution.value') }}</div>
                        <div class="investment-figure evolution-money">{{ moneyToday }}</div>
                    </div>
                    <div class="evolution-row mt-4" :class="`evolution-${row.key}`" :key="row.key" v-for="row in rows">
                        <div class="text-caption text-medium-emphasis">{{ row.name }}</div>
                        <div class="investment-figure">{{ row.amount }}</div>
                        <div class="text-body-2">{{ row.detail }}</div>
                    </div>

                    <div class="evolution-sentence mt-4" v-if="sentence">{{ sentence }}</div>
                    <div class="text-caption text-medium-emphasis mt-2" v-if="today.ipcaPartial">{{ tt('investments.evolution.partial') }}</div>
                    <div class="text-caption text-medium-emphasis mt-1" v-if="ratesThrough">{{ ratesThrough }}</div>
                </v-card-text>
            </v-card>
        </v-col>
    </v-row>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { computed, onMounted, ref } from 'vue';
import { useTheme } from 'vuetify';

import { formatEvolutionMonth, useEvolution } from '@/views/base/finance/investments/evolution.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import { ThemeType } from '@/core/theme.ts';
import { getChartFontFamily, getChartPalette } from '@/lib/ui/chart.ts';

const theme = useTheme();
const ui = useDesktopSaveUi();
const { tt } = ui;
const { visible, months, monthsWithNumbers, today, moneyToday, rows, sentence, gapTexts, accountTexts, skippedCurrencies, ratesThrough, format, reload } = useEvolution(ui);

const showNumbers = ref<boolean>(false);

function amountText(cents: number | null): string {
    return cents === null ? tt('investments.evolution.noNumbers') : format(cents);
}

const chartOptions = computed<object>(() => {
    const palette = getChartPalette(theme.global.name.value === ThemeType.Dark);
    const series = (name: string, color: string, data: (number | null)[]) => ({
        name, type: 'bar', data, barMaxWidth: 16, barGap: '15%', animation: false,
        itemStyle: { color, borderRadius: [4, 4, 0, 0] }
    });

    return {
        textStyle: { fontFamily: getChartFontFamily() },
        legend: { top: 0, textStyle: { color: palette.text } },
        grid: { left: 0, right: 0, top: 40, bottom: 0, containLabel: true },
        tooltip: {
            trigger: 'axis',
            backgroundColor: theme.global.current.value.colors.surface,
            borderColor: palette.grid,
            textStyle: { color: palette.text },
            valueFormatter: (value: number | undefined) => amountText(value ?? null)
        },
        xAxis: {
            type: 'category',
            data: months.value.map(row => formatEvolutionMonth(row.month)),
            axisTick: { show: false },
            axisLine: { lineStyle: { color: palette.grid } },
            axisLabel: { color: palette.secondaryText }
        },
        yAxis: {
            type: 'value',
            splitLine: { lineStyle: { color: palette.grid } },
            axisLabel: { color: palette.secondaryText, formatter: (value: number) => format(value) }
        },
        series: [
            series(tt('investments.evolution.value'), palette.single, months.value.map(row => row.value)),
            series(tt('investments.evolution.invested'), palette.expense, months.value.map(row => row.invested))
        ]
    };
});

defineExpose({ reload });

onMounted(() => {
    reload();
});
</script>

<style>
.evolution-chart {
    width: 100%;
    height: 300px;
}

.evolution-table td {
    font-variant-numeric: tabular-nums;
}

.evolution-sentence {
    font-weight: 700;
}
</style>
