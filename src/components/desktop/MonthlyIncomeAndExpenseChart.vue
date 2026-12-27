<template>
    <div class="overview-monthly-chart">
        <v-card-text class="overview-monthly-chart-container overview-monthly-chart-overlay" v-if="loading && !hasAnyData">
            <div class="overview-monthly-chart-skeleton-container h-100" style="margin-top: -10px">
                <div class="d-flex w-100 h-100 align-center justify-center"
                     :key="itemIdx" v-for="itemIdx in [ 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12 ]">
                    <v-skeleton-loader class="overview-monthly-chart-skeleton" width="16" :loading="true"></v-skeleton-loader>
                </div>
            </div>
        </v-card-text>

        <v-card-text class="overview-monthly-chart-container overview-monthly-chart-overlay" v-else-if="!loading && !hasAnyData">
            <div class="d-flex flex-column align-center justify-center w-100 h-100">
                <span class="text-title-medium mt-n13">{{ tt('No data') }}</span>
            </div>
        </v-card-text>

        <div ref="chartElement" class="overview-monthly-chart-measure">
            <v-chart autoresize class="overview-monthly-chart-container" :class="{ 'readonly': !hasAnyData }"
                     :option="chartOptions" :update-options="{ notMerge: true }"
                     @click="clickItem"/>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';
import type { ECElementEvent } from 'echarts/core';
import type { CallbackDataParams } from 'echarts/types/dist/shared';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';

import { TextDirection } from '@/core/text.ts';
import type { BigDecimal, HiddenAmount } from '@/core/numeral.ts';
import { TrendChartType } from '@/core/statistics.ts';
import { TransactionType } from '@/core/transaction.ts';
import { DISPLAY_HIDDEN_AMOUNT, INCOMPLETE_AMOUNT_SUFFIX } from '@/consts/numeral.ts';

import { type TransactionMonthlyIncomeAndExpenseData } from '@/models/transaction.ts';

import { getValueAxisCap, getVisibleMonthStart } from '@/lib/chart_months.ts';
import { getChartFontFamily, getChartPalette } from '@/lib/ui/chart.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { getExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';

export interface MonthlyIncomeAndExpenseCardClickEvent {
    transactionType: TransactionType;
    monthStartTime: number;
}

const props = defineProps<{
    loading: boolean;
    data: TransactionMonthlyIncomeAndExpenseData[];
    chartType: number;
    transactionTypes: number[];
    disabled: boolean;
    isDarkMode?: boolean;
    enableClickItem?: boolean;
    hideLegend?: boolean;
    hideXAxisLabels?: boolean;
    noMargin?: boolean;
    smoothCurve?: boolean;
}>();

const emit = defineEmits<{
    (e: 'click', event: MonthlyIncomeAndExpenseCardClickEvent): void;
}>();

const {
    tt,
    getCurrentLanguageTextDirection,
    getCurrentLanguageTag,
    formatDateTimeToGregorianLikeShortMonth,
    formatAmountToLocalizedNumeralsWithCurrency
} = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();

const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());
const showAmountInHomePage = computed<boolean>(() => settingsStore.appSettings.showAmountInHomePage);
const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
const showIncome = computed<boolean>(() => props.transactionTypes.includes(TransactionType.Income));
const showExpense = computed<boolean>(() => props.transactionTypes.includes(TransactionType.Expense));
const showIncomeAndExpense = computed<boolean>(() => showIncome.value && showExpense.value);
const hasAnyData = computed<boolean>(() => {
    if (!props.data || !props.data.length || props.data.length < 1) {
        return false;
    }

    for (const item of props.data) {
        if ((showIncome.value && !item.incomeAmount.isZero()) || (showExpense.value && !item.expenseAmount.isZero())) {
            return true;
        }
    }

    return false;
});

const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, props.isDarkMode));

const chartElement = useTemplateRef<HTMLElement>('chartElement');
const chartWidth = ref<number>(0);
let resizeObserver: ResizeObserver | null = null;

onMounted(() => {
    const element = chartElement.value;

    if (element) {
        resizeObserver = new ResizeObserver(entries => chartWidth.value = entries[0]?.contentRect.width ?? 0);
        resizeObserver.observe(element);
    }
});

onBeforeUnmount(() => resizeObserver?.disconnect());

const visibleData = computed<TransactionMonthlyIncomeAndExpenseData[]>(() => {
    const data = props.data ?? [];
    const start = getVisibleMonthStart(data.map(item => ({
        income: showIncome.value ? item.incomeAmount.toDoubleNumber() : 0,
        expense: showExpense.value ? item.expenseAmount.toDoubleNumber() : 0
    })), chartWidth.value);

    return data.slice(start);
});

const chartOptions = computed<object>(() => {
    const palette = getChartPalette(props.isDarkMode);
    const isArea = props.chartType === TrendChartType.Area.type;
    const data = visibleData.value;
    const monthNames: string[] = data.map(item => formatDateTimeToGregorianLikeShortMonth(parseDateTimeFromUnixTime(item.monthStartTime)));
    // only used for echarts rendering, the actual value is in props.data
    const incomeAmounts: number[] = data.map(item => item.incomeAmount.toDoubleNumber());
    const expenseAmounts: number[] = data.map(item => item.expenseAmount.toDoubleNumber());
    const shownAmounts = [ ...(showIncome.value ? incomeAmounts : []), ...(showExpense.value ? expenseAmounts : []) ];
    const cap = isArea ? undefined : getValueAxisCap(shownAmounts);
    const isOverspent = (index: number): boolean => showIncomeAndExpense.value && expenseAmounts[index]! > incomeAmounts[index]!;
    const hasOverspentMonth = !isArea && data.some((_, index) => isOverspent(index));
    // the values are written on the bars when each month has room for two of them
    const showLabels = !isArea && showAmountInHomePage.value && chartWidth.value / Math.max(3, data.length) >= 90;
    // fewer than three months stay aligned to the left
    while (!isArea && monthNames.length > 0 && monthNames.length < 3) {
        monthNames.push('');
    }

    const barSeries = (amounts: number[], color: (index: number) => string, labelColor: string) => ({
        type: isArea ? 'line' : 'bar',
        areaStyle: isArea ? {} : undefined,
        smooth: props.smoothCurve,
        showSymbol: false,
        itemStyle: {
            color: color(-1),
            borderRadius: isArea ? undefined : [ 4, 4, 0, 0 ]
        },
        emphasis: {
            focus: 'series',
            labelLine: {
                show: false
            }
        },
        barMinWidth: isArea ? undefined : 8,
        barMaxWidth: isArea ? undefined : 44,
        barGap: '6%',
        barCategoryGap: '30%',
        data: amounts.map((amount, index) => {
            const capped = cap !== undefined && amount > cap;

            return {
                value: capped ? cap : amount,
                itemStyle: isArea ? undefined : { color: color(index) },
                label: {
                    show: showLabels || (capped && showAmountInHomePage.value),
                    position: 'top',
                    color: labelColor,
                    fontSize: 12,
                    // amounts are stored in cents
                    formatter: () => formatCompactAmount(amount / 100)
                }
            };
        })
    });

    return {
        // the canvas ignores the CSS rule for reduced motion
        animation: !window.matchMedia('(prefers-reduced-motion: reduce)').matches,
        textStyle: {
            fontFamily: getChartFontFamily()
        },
        tooltip: {
            trigger: 'axis',
            axisPointer: props.chartType === TrendChartType.Area.type ? {
                type: 'cross',
                label: {
                    show: showAmountInHomePage.value,
                    backgroundColor: props.isDarkMode ? '#333' : '#fff',
                    color: props.isDarkMode ? '#eee' : '#333'
                }
            } : {
                type: 'shadow',
                shadowStyle: {
                    color: props.isDarkMode ? 'rgba(210, 210, 210, 0.05)' : 'rgba(120, 120, 120, 0.05)'
                }
            },
            backgroundColor: props.isDarkMode ? '#333' : '#fff',
            borderColor: props.isDarkMode ? '#333' : '#fff',
            textStyle: {
                color: props.isDarkMode ? '#eee' : '#333'
            },
            formatter: (params: CallbackDataParams[]) => {
                let incomeAmount: string | null = null;
                let expenseAmount: string | null = null;

                for (const param of params) {
                    const dataIndex = param.dataIndex;
                    const data = visibleData.value[dataIndex] as TransactionMonthlyIncomeAndExpenseData;

                    if (param.seriesId === 'seriesIncome') {
                        incomeAmount = getDisplayIncomeAmount(data);
                    } else if (param.seriesId === 'seriesExpense') {
                        expenseAmount = getDisplayExpenseAmount(data);
                    }
                }

                return `<table>` +
                    `<thead>` +
                    `<tr>` +
                    `<td colspan="2" class="text-start">${params[0]?.name}</td>` +
                    `</tr>` +
                    `</thead>` +
                    `<tbody>` +
                    (
                        incomeAmount !== null ?
                            `<tr>` +
                            `<td><span class="overview-monthly-chart-tooltip-indicator bg-income me-1"></span><span class="me-4">${tt('Income')}</span></td>` +
                            `<td><strong>${incomeAmount}</strong></td>` +
                            `</tr>` : ''
                    )+
                    (
                        expenseAmount !== null ?
                            `<tr>` +
                            `<td><span class="overview-monthly-chart-tooltip-indicator bg-expense me-1"></span><span class="me-4">${tt('Expense')}</span></td>` +
                            `<td><strong>${expenseAmount}</strong></td>` +
                            `</tr>` : ''
                    ) +
                    `</tbody>` +
                    `</table>`;
            }
        },
        legend: {
            show: !props.hideLegend,
            bottom: 5,
            itemWidth: 14,
            itemHeight: 14,
            textStyle: {
                color: palette.secondaryText,
                fontSize: 12
            },
            icon: 'circle',
            data: [
                ...(showIncome.value ? [tt('Income')] : []),
                ...(showExpense.value ? [tt('Expense')] : []),
                ...(hasOverspentMonth ? [tt('Spent more than earned')] : [])
            ]
        },
        grid: {
            left: props.noMargin ? 0 : 10,
            right: props.noMargin ? 0 : 10,
            top: showLabels || cap !== undefined ? 20 : (props.noMargin ? 5 : 10),
            bottom: (!props.hideXAxisLabels ? 24 : 8) + (!props.hideLegend ? 25 : 0)
        },
        xAxis: {
            type: 'category',
            data: monthNames,
            boundaryGap: !isArea,
            inverse: textDirection.value === TextDirection.RTL,
            axisLine: {
                show: false
            },
            axisTick: {
                show: false
            },
            axisLabel: {
                show: !props.hideXAxisLabels,
                color: palette.secondaryText,
                fontSize: 12
            }
        },
        yAxis: {
            type: 'value',
            max: cap,
            axisLabel: {
                show: false
            },
            axisPointer: isArea ? {
                label: {
                    show: showAmountInHomePage.value,
                    formatter: (params: CallbackDataParams) => {
                        return getDisplayAmount(parseBigDecimal(params.value as number).truncate(), false);
                    }
                }
            } : undefined,
            splitLine: {
                lineStyle: {
                    color: palette.grid,
                    width: 1
                }
            }
        },
        series: [
            ...(showIncome.value ? [{
                ...barSeries(incomeAmounts, () => showIncomeAndExpense.value ? palette.income : palette.single, amountColors.value.incomeAmountColor),
                id: 'seriesIncome',
                name: tt('Income')
            }] : []),
            ...(showExpense.value ? [{
                ...barSeries(expenseAmounts, index => !showIncomeAndExpense.value ? palette.single : (index >= 0 && isOverspent(index) ? palette.overspent : palette.expense), amountColors.value.expenseAmountColor),
                id: 'seriesExpense',
                name: tt('Expense')
            }] : []),
            // legend entry only, explaining the amber bar
            ...(hasOverspentMonth ? [{
                type: 'line',
                name: tt('Spent more than earned'),
                itemStyle: { color: palette.overspent },
                data: []
            }] : [])
        ]
    };
});

function formatCompactAmount(amount: number): string {
    return new Intl.NumberFormat(getCurrentLanguageTag(), { notation: 'compact', maximumFractionDigits: 1 }).format(amount);
}

function getDisplayCurrency(value: BigDecimal | HiddenAmount, currencyCode: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(value, currencyCode);
}

function getDisplayAmount(amount: BigDecimal, incomplete: boolean): string {
    if (!showAmountInHomePage.value) {
        return getDisplayCurrency(DISPLAY_HIDDEN_AMOUNT, defaultCurrency.value);
    }

    return getDisplayCurrency(amount, defaultCurrency.value) + (incomplete ? INCOMPLETE_AMOUNT_SUFFIX : '');
}

function getDisplayIncomeAmount(data: TransactionMonthlyIncomeAndExpenseData): string {
    return getDisplayAmount(data.incomeAmount, data.incompleteIncomeAmount);
}

function getDisplayExpenseAmount(data: TransactionMonthlyIncomeAndExpenseData): string {
    return getDisplayAmount(data.expenseAmount, data.incompleteExpenseAmount);
}

function clickItem(e: ECElementEvent): void {
    if (!props.enableClickItem || !props.data || e.componentType !== 'series') {
        return;
    }

    const clickData = visibleData.value[e.dataIndex];

    if (clickData && e.seriesId === 'seriesIncome') {
        emit('click', {
            transactionType: TransactionType.Income,
            monthStartTime: clickData.monthStartTime
        });
    } else if (clickData && e.seriesId === 'seriesExpense') {
        emit('click', {
            transactionType: TransactionType.Expense,
            monthStartTime: clickData.monthStartTime
        });
    }
}
</script>

<style>
.overview-monthly-chart {
    flex: 1 1 0;
    min-height: 0;
    position: relative;
}

.overview-monthly-chart-measure {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
}

.overview-monthly-chart-overlay {
    position: absolute !important;
    z-index: 10;
    inset: 0;
}

.overview-monthly-chart-skeleton-container {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
}

.overview-monthly-chart-skeleton {
    height: 80%;
}

.overview-monthly-chart-tooltip-indicator {
    display: inline-block;
    width: 10px;
    height: 10px;
    border-radius: 10px;
}
</style>
