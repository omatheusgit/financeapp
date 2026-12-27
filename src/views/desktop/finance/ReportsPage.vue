<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div data-tour="page-title" class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiChartBar" class="me-2" />
                                <span>{{ tt('Where the money went') }}</span>
                                <v-btn density="compact" color="default" variant="text" class="ms-2"
                                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload">
                                    <template #loader>
                                        <v-progress-circular indeterminate size="20"/>
                                    </template>
                                    <v-icon :icon="mdiRefresh" size="24" />
                                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                                </v-btn>
                                <v-spacer/>
                                <v-btn density="comfortable" variant="text" class="me-1" :icon="true" :aria-label="tt('Previous month')"
                                       :disabled="flowLoading || !canShiftFlowBack" @click="shiftFlowMonth(-1)">
                                    <v-icon :icon="mdiChevronLeft" />
                                </v-btn>
                                <v-select density="compact" variant="outlined" hide-details class="reports-period-select"
                                          item-title="title" item-value="value" :aria-label="tt('Month')"
                                          :disabled="flowLoading" :items="flowMonthOptions" v-model="flowMonth" />
                                <v-btn density="comfortable" variant="text" class="ms-1" :icon="true" :aria-label="tt('Next month')"
                                       :disabled="flowLoading || !canShiftFlowForward" @click="shiftFlowMonth(1)">
                                    <v-icon :icon="mdiChevronRight" />
                                </v-btn>
                            </div>
                        </template>

                        <v-card-text>
                            <v-skeleton-loader class="reports-skeleton" type="heading, list-item-avatar@4" v-if="!flowShown && (loading || flowLoading)" />
                            <div class="reports-flow" :class="{ 'reports-flow--updating': flowLoading, 'reports-grown': grown }" :aria-busy="flowLoading" v-else>
                                <v-row>
                                    <v-col cols="12" sm="4">
                                        <div class="reports-tile">
                                            <span class="text-body-small">{{ tt('Inflows') }}</span>
                                            <span class="text-headline-small font-weight-bold" :style="{ color: amountColors.incomeAmountColor }">{{ formatCentavos(flow.incomeTotal) }}</span>
                                        </div>
                                    </v-col>
                                    <v-col cols="12" sm="4">
                                        <div class="reports-tile">
                                            <span class="text-body-small">{{ tt('Outflows') }}</span>
                                            <span class="text-headline-small font-weight-bold" :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(flow.expenseTotal) }}</span>
                                        </div>
                                    </v-col>
                                    <v-col cols="12" sm="4">
                                        <div class="reports-tile">
                                            <span class="text-body-small">{{ tt('Left over') }}</span>
                                            <span class="text-headline-small font-weight-bold" :class="{ 'text-error': flow.incomeTotal < flow.expenseTotal }">{{ formatCentavos(flow.incomeTotal - flow.expenseTotal) }}</span>
                                        </div>
                                    </v-col>
                                </v-row>

                                <div class="reports-flow-focus mt-2" tabindex="0" role="group" :aria-label="tt('Where the money went')" @keydown="onFlowKeydown">
                                    <p class="text-body-medium text-error mt-4" v-if="flowFailed">{{ tt('Could not load the flow of this month.') }}</p>
                                    <p class="text-body-medium mt-4" v-else-if="!spendingRows.length">{{ tt('No spending in this month.') }}</p>
                                    <template v-else>
                                        <p class="text-body-small text-medium-emphasis mt-2 mb-1">{{ comparisonText }}</p>
                                        <button type="button" class="reports-spending-row" :key="row.id" v-for="row in spendingRows"
                                                @click="openCategory(row.id)">
                                            <span class="ebk-tone-badge ebk-tone-badge--sm" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                                                <ItemIcon size="1.25rem" :icon-type="getCategoryIconType(getCategory(row.id)?.iconType)"
                                                          :icon-id="getCategory(row.id)?.icon ?? ''" />
                                            </span>
                                            <span class="reports-spending-main">
                                                <span class="d-flex align-baseline">
                                                    <span class="text-truncate">{{ getCategory(row.id)?.name ?? '-' }}</span>
                                                    <span class="text-body-small text-medium-emphasis ms-2">{{ formatPercent(row.percent) }}</span>
                                                </span>
                                                <v-progress-linear rounded height="6" color="primary" class="ebk-bar mt-1" :model-value="row.percent" />
                                            </span>
                                            <span class="reports-spending-value">{{ formatCentavos(row.cents) }}</span>
                                            <span class="reports-spending-change text-body-small" :class="changeClass(row.changePercent)">
                                                {{ row.changePercent === null ? tt('newSpending') : formatChange(row.changePercent) }}
                                            </span>
                                        </button>
                                    </template>
                                </div>
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div data-tour="compare" class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiCalendarMonth" class="me-2" />
                                <span>{{ tt('Month by month') }}</span>
                                <v-spacer/>
                                <v-switch density="compact" color="primary" hide-details class="me-4 flex-grow-0"
                                          :label="tt('Show by payment month')" v-model="showPaymentMonth" v-if="hasPaymentMonths" />
                                <v-btn density="comfortable" variant="text" :prepend-icon="mdiDownload" :disabled="loading || !monthlyTotals.length"
                                       @click="exportMonthlyCsv">{{ tt('Export CSV') }}</v-btn>
                            </div>
                        </template>

                        <monthly-income-and-expense-chart class="reports-monthly-chart" :data="monthlyChartData"
                                                          :is-dark-mode="isDarkMode" :loading="loading" :disabled="loading"
                                                          :enable-click-item="false" :chart-type="TrendChartType.Column.type"
                                                          :transaction-types="[ TransactionType.Income, TransactionType.Expense ]" />

                        <v-card-text class="text-body-small text-medium-emphasis py-2" v-if="showPaymentMonth">
                            {{ tt('paymentMonthHint') }}
                            <router-link to="/finance/bills" v-if="unconfiguredCardPurchases">{{ tt('cashBasisUnconfigured', { count: unconfiguredCardPurchases }) }}</router-link>
                        </v-card-text>

                        <v-table density="compact" class="table-striped">
                            <thead>
                            <tr>
                                <th>{{ tt('Month') }}</th>
                                <th class="text-right">{{ tt('Inflows') }}</th>
                                <th class="text-right">{{ tt('Outflows') }}</th>
                                <th class="text-right" v-if="showPaymentMonth">{{ tt('cashBasisCash') }}</th>
                                <th class="text-right">{{ tt('Left over') }}</th>
                                <th class="text-right">{{ tt('Outflows vs previous month') }}</th>
                            </tr>
                            </thead>
                            <tbody>
                            <tr :key="month.month" v-for="month in reversedMonthlyTotals">
                                <td>{{ formatMonth(month.month) }}</td>
                                <td class="text-right text-no-wrap text-income">{{ formatAmount(month.income) }}</td>
                                <td class="text-right text-no-wrap text-expense">{{ formatAmount(month.expense) }}</td>
                                <td class="text-right text-no-wrap" v-if="showPaymentMonth">{{ formatPaymentMonth(month.month) }}</td>
                                <td class="text-right text-no-wrap" :class="{ 'text-error': month.net.isNegative() }">{{ formatAmount(month.net) }}</td>
                                <td class="text-right" :class="changeClass(month.expenseChangePercent)">{{ formatChange(month.expenseChangePercent) }}</td>
                            </tr>
                            </tbody>
                        </v-table>
                    </v-card>
                </v-col>

                <v-col cols="12" v-if="hasBusiness">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiBriefcaseOutline" class="me-2" />
                                <span>{{ tt('Business (last 12 months)') }}</span>
                            </div>
                        </template>

                        <v-card-text>
                            <p class="text-body-medium text-error" v-if="businessFailed">{{ tt('Could not load the business summary.') }}</p>
                            <template v-else-if="business">
                                <v-row>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('Business revenue') }}</span>
                                        <span class="text-headline-small font-weight-bold" :style="{ color: amountColors.incomeAmountColor }">{{ formatCentavos(business.revenue) }}</span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('DAS paid') }}</span>
                                        <span class="text-headline-small font-weight-bold" :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(business.das) }}</span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('Other business expenses') }}</span>
                                        <span class="text-headline-small font-weight-bold" :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(business.otherExpense) }}</span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('Business result') }}</span>
                                        <span class="text-headline-small font-weight-bold">{{ formatCentavos(business.result) }}</span>
                                    </div>
                                </v-col>
                                </v-row>
                                <p class="text-body-medium mt-4" v-if="business.proLabore">{{ tt('Pro-labore received') }}: <b>{{ formatCentavos(business.proLabore) }}</b></p>
                                <p class="text-body-small mt-2">{{ tt('Counts the entries of the “Empresa” category, in inflows and outflows.') }}</p>
                            </template>
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12">
                    <v-expansion-panels class="reports-panels" multiple>
                        <v-expansion-panel>
                            <v-expansion-panel-title>
                                <v-icon :icon="mdiCalendarWeek" class="me-2" />{{ tt('Compare days') }}
                            </v-expansion-panel-title>
                            <v-expansion-panel-text>
                        <v-card-text class="px-0">
                            <v-select density="compact" variant="outlined" hide-details class="reports-period-select mb-3"
                                      item-title="displayName" item-value="type" :aria-label="tt('Period')"
                                      :disabled="loading" :items="weekCountOptions" v-model="weekCount" />
                            <v-chip-group mandatory selected-class="text-primary" v-model="weekday">
                                <v-chip filter variant="outlined" :value="item.type" :key="item.type"
                                        v-for="item in weekdayOptions">{{ item.displayName }}</v-chip>
                            </v-chip-group>

                            <v-row class="mt-2">
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('format.misc.averageSpendingOnWeekday', { weekday: weekdayName }) }}</span>
                                        <span class="text-headline-small font-weight-bold">{{ formatAmount(weekdayComparison.averageExpense) }}</span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('format.misc.latestWeekdayVsAverage', { weekday: weekdayName }) }}</span>
                                        <span class="text-headline-small font-weight-bold" :class="changeClass(weekdayComparison.latestVsAverageExpensePercent)">
                                            {{ formatChange(weekdayComparison.latestVsAverageExpensePercent) }}
                                        </span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('format.misc.mostExpensiveWeekday', { weekday: weekdayName }) }}</span>
                                        <span class="text-headline-small font-weight-bold">{{ weekdayComparison.highestExpenseDate ? formatDate(weekdayComparison.highestExpenseDate) : '-' }}</span>
                                    </div>
                                </v-col>
                                <v-col cols="12" sm="6" md="3">
                                    <div class="reports-tile">
                                        <span class="text-body-small">{{ tt('format.misc.weekdaysWithoutSpending', { weekday: weekdayName }) }}</span>
                                        <span class="text-headline-small font-weight-bold">{{ weekdayComparison.daysWithoutExpense }} / {{ weekdayComparison.days.length }}</span>
                                    </div>
                                </v-col>
                            </v-row>

                            <v-chart autoresize class="reports-weekday-chart mt-4" :option="weekdayChartOptions"
                                     @click="clickWeekdayChart" />
                        </v-card-text>
                            </v-expansion-panel-text>
                        </v-expansion-panel>
                        <v-expansion-panel>
                            <v-expansion-panel-title>
                                <v-icon :icon="mdiCalendarMonth" class="me-2" />{{ tt('Day against day') }}
                            </v-expansion-panel-title>
                            <v-expansion-panel-text>
                        <v-card-text class="px-0 reports-day-against-day">
                            <v-row>
                                <v-col cols="6">
                                    <v-text-field type="date" density="compact" variant="outlined" hide-details
                                                  :label="tt('First day')" :min="minDate" :max="today" v-model="firstDate" />
                                </v-col>
                                <v-col cols="6">
                                    <v-text-field type="date" density="compact" variant="outlined" hide-details
                                                  :label="tt('Second day')" :min="minDate" :max="today" v-model="secondDate" />
                                </v-col>
                            </v-row>

                            <v-table class="mt-4" density="comfortable">
                                <thead>
                                <tr>
                                    <th></th>
                                    <th class="text-right">{{ firstDayTotals ? formatDateWithWeekday(firstDayTotals.date) : '-' }}</th>
                                    <th class="text-right">{{ secondDayTotals ? formatDateWithWeekday(secondDayTotals.date) : '-' }}</th>
                                </tr>
                                </thead>
                                <tbody>
                                <tr>
                                    <td>{{ tt('Outflows') }}</td>
                                    <td class="text-right" :style="{ color: amountColors.expenseAmountColor }">{{ firstDayTotals ? formatAmount(firstDayTotals.expense) : '-' }}</td>
                                    <td class="text-right" :style="{ color: amountColors.expenseAmountColor }">{{ secondDayTotals ? formatAmount(secondDayTotals.expense) : '-' }}</td>
                                </tr>
                                <tr>
                                    <td>{{ tt('Inflows') }}</td>
                                    <td class="text-right" :style="{ color: amountColors.incomeAmountColor }">{{ firstDayTotals ? formatAmount(firstDayTotals.income) : '-' }}</td>
                                    <td class="text-right" :style="{ color: amountColors.incomeAmountColor }">{{ secondDayTotals ? formatAmount(secondDayTotals.income) : '-' }}</td>
                                </tr>
                                </tbody>
                            </v-table>

                            <p class="text-body-medium mt-4" v-if="firstDayTotals && secondDayTotals">{{ dayAgainstDayText }}</p>
                            <p class="text-body-medium text-warning mt-4" v-if="hasDateOutsideHistory">{{ tt('Pick dates from the last 13 months.') }}</p>

                            <div class="text-title-small mt-6 mb-2" v-if="firstDayTotals && secondDayTotals">{{ tt('By category') }}</div>
                            <v-progress-linear indeterminate v-if="categoryRowsLoading" />
                            <p class="text-body-medium" v-else-if="firstDayTotals && secondDayTotals && !categoryRows.length">{{ tt('No spending on these days') }}</p>
                            <v-table density="compact" v-else-if="categoryRows.length">
                                <tbody>
                                <tr :key="row.categoryId" v-for="row in categoryRows">
                                    <td>
                                        <div class="d-flex align-center">
                                            <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                                                <ItemIcon size="1.25rem" :icon-type="getCategoryIconType(getCategory(row.categoryId)?.iconType)"
                                                          :icon-id="getCategory(row.categoryId)?.icon ?? ''" />
                                            </span>
                                            <span class="text-truncate ms-2">{{ getCategory(row.categoryId)?.name ?? '-' }}</span>
                                        </div>
                                    </td>
                                    <td class="text-right text-no-wrap">{{ formatAmount(row.first) }}</td>
                                    <td class="text-right text-no-wrap">{{ formatAmount(row.second) }}</td>
                                    <td class="text-right text-no-wrap" :class="{ 'text-error': row.difference.isPositive(), 'text-success': row.difference.isNegative() }">
                                        {{ row.difference.isPositive() ? '+' : '' }}{{ formatAmount(row.difference) }}
                                    </td>
                                </tr>
                                </tbody>
                            </v-table>
                        </v-card-text>
                            </v-expansion-panel-text>
                        </v-expansion-panel>
                    </v-expansion-panels>
                </v-col>
            </v-row>
        </template>
    </main-page-layout>

    <snack-bar ref="snackbar" />
    <category-drill-dialog ref="drillDialog" />
</template>

<script setup lang="ts">
import MainPageLayout from '@/components/desktop/MainPageLayout.vue';
import SnackBar from '@/components/desktop/SnackBar.vue';
import CategoryDrillDialog from '@/components/desktop/CategoryDrillDialog.vue';

import { computed, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useTheme } from 'vuetify';
import type { ECElementEvent } from 'echarts/core';

import { useI18n } from '@/locales/helpers.ts';
import { useReportsPageBase, getDateUnixTimeRange } from '@/views/base/finance/ReportsPageBase.ts';

import { ThemeType } from '@/core/theme.ts';
import { DateRange } from '@/core/datetime.ts';
import { TrendChartType } from '@/core/statistics.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { TransactionMonthlyIncomeAndExpenseData } from '@/models/transaction.ts';

import { getChartFontFamily, getChartPalette } from '@/lib/ui/chart.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import { CategoryType } from '@/core/category.ts';
import { getYearMonthFirstUnixTime } from '@/lib/datetime.ts';
import { getMonthDeltaOfKey } from '@/lib/category_drill.ts';
import { getCategoryIconType } from '@/lib/icon.ts';

import {
    mdiRefresh,
    mdiCalendarWeek,
    mdiCalendarMonth,
    mdiDownload,
    mdiChartBar,
    mdiBriefcaseOutline,
    mdiChevronLeft,
    mdiChevronRight
} from '@mdi/js';

type SnackBarType = InstanceType<typeof SnackBar>;

const router = useRouter();
const theme = useTheme();

const { tt } = useI18n();
const {
    loading,
    today,
    minDate,
    weekday,
    weekCount,
    weekCountOptions,
    weekdayOptions,
    weekdayName,
    firstDate,
    secondDate,
    amountColors,
    weekdayComparison,
    firstDayTotals,
    secondDayTotals,
    hasDateOutsideHistory,
    dayAgainstDayText,
    monthlyTotals,
    hasPaymentMonths,
    showPaymentMonth,
    unconfiguredCardPurchases,
    getPaymentMonthAmount,
    categoryRows,
    categoryRowsLoading,
    flowMonth,
    flowMonthOptions,
    flow,
    spendingRows,
    comparisonText,
    flowLoading,
    flowFailed,
    business,
    businessFailed,
    hasBusiness,
    getFlowListRoute,
    getFlowDrillRequest,
    shiftFlowMonth,
    canShiftFlowBack,
    canShiftFlowForward,
    getCategory,
    formatAmount,
    formatChange,
    formatDate,
    formatDateWithWeekday,
    formatMonth,
    formatCentavos,
    exportMonthlyCsv,
    loadData
} = useReportsPageBase(() => theme.global.name.value === ThemeType.Dark);

const snackbar = useTemplateRef<SnackBarType>('snackbar');
const drillDialog = useTemplateRef<InstanceType<typeof CategoryDrillDialog>>('drillDialog');

const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);
// the placeholder is only for the first month shown: later ones replace it in place, so bars go from the old value to the new one
const flowShown = ref<boolean>(false);
// after the first fill, a row that changes place must not fill its bar from zero again
const grown = ref<boolean>(false);
let grownTimer: number | undefined;

watch(flowLoading, (value, oldValue) => {
    if (oldValue && !value && !flowShown.value) {
        flowShown.value = true;
        grownTimer = window.setTimeout(() => grown.value = true, 600);
    }
});

onBeforeUnmount(() => window.clearTimeout(grownTimer));

const reversedMonthlyTotals = computed(() => [ ...monthlyTotals.value ].reverse());

const monthlyChartData = computed<TransactionMonthlyIncomeAndExpenseData[]>(() => monthlyTotals.value.map(month => ({
    monthStartTime: getYearMonthFirstUnixTime(month.month as `${number}-${number}`),
    incomeAmount: month.income,
    expenseAmount: month.expense,
    incompleteIncomeAmount: month.incomplete,
    incompleteExpenseAmount: month.incomplete
})));

const weekdayChartOptions = computed<object>(() => {
    const days = weekdayComparison.value.days;
    const average = weekdayComparison.value.averageExpense.toDoubleNumber();
    const palette = getChartPalette(isDarkMode.value);
    const axisColor = palette.secondaryText;

    return {
        animation: !window.matchMedia('(prefers-reduced-motion: reduce)').matches,
        textStyle: { fontFamily: getChartFontFamily() },
        grid: { left: 16, right: 16, top: 24, bottom: 8, containLabel: true },
        tooltip: {
            trigger: 'axis',
            formatter: (params: { dataIndex: number }[]) => {
                const day = days[params[0]?.dataIndex ?? 0];

                if (!day) {
                    return '';
                }

                return `${formatDateWithWeekday(day.date)}<br/>${tt('Outflows')}: <b>${formatAmount(day.expense)}</b><br/>${tt('Average')}: ${formatAmount(weekdayComparison.value.averageExpense)}`;
            }
        },
        xAxis: {
            type: 'category',
            data: days.map(day => formatDate(day.date)),
            axisLine: { lineStyle: { color: axisColor } },
            axisTick: { show: false }
        },
        yAxis: {
            type: 'value',
            axisLabel: { show: false },
            splitLine: { lineStyle: { color: palette.grid } }
        },
        series: [
            {
                type: 'bar',
                name: tt('Outflows'),
                barMaxWidth: 28,
                itemStyle: { color: palette.single, borderRadius: [ 4, 4, 0, 0 ] },
                data: days.map(day => day.expense.toDoubleNumber())
            },
            {
                type: 'line',
                name: tt('Average'),
                symbol: 'none',
                silent: true,
                lineStyle: { color: axisColor, type: 'dashed', width: 2 },
                endLabel: { show: true, color: axisColor, formatter: () => tt('Average') },
                data: days.map(() => average)
            }
        ]
    };
});

function changeClass(percent: number | null): string {
    if (percent === null || percent === 0) {
        return '';
    }

    // more spending is bad, less spending is good
    return percent > 0 ? 'text-error' : 'text-success';
}

function clickWeekdayChart(e: ECElementEvent): void {
    const day = weekdayComparison.value.days[e.dataIndex];

    if (!day) {
        return;
    }

    const range = getDateUnixTimeRange(day.date);

    if (!range) {
        return;
    }

    // built directly so the list does not apply the home page filters, which this report does not use
    router.push(`/transaction/list?type=${TransactionType.Expense}&dateType=${DateRange.Custom.type}&minTime=${range.minTime}&maxTime=${range.maxTime}`);
}

function formatPercent(percent: number): string {
    return `${percent.toLocaleString(undefined, { maximumFractionDigits: 1 })}%`;
}

function formatPaymentMonth(month: string): string {
    const cents = getPaymentMonthAmount(month);
    return cents === null ? '-' : formatCentavos(cents);
}

// a spending category opens its breakdown; the transaction list is the fallback
function openCategory(categoryId: string): void {
    if (flowLoading.value) {
        return; // the rows on screen are still the ones of the month before
    }

    const request = getFlowDrillRequest(categoryId);

    if (request && drillDialog.value) {
        drillDialog.value.open(request);
        return;
    }

    const route = getFlowListRoute(categoryId);

    if (route) {
        router.push(route);
    }
}

function onFlowKeydown(event: KeyboardEvent): void {
    const delta = getMonthDeltaOfKey(event.key);

    if (delta && !event.altKey && !event.ctrlKey && !event.metaKey && shiftFlowMonth(delta)) {
        event.preventDefault();
    }
}

function reload(): void {
    loadData().catch(error => {
        if (!error.processed) {
            snackbar.value?.showError(error);
        }
    });
}

reload();
</script>

<style>
.reports-period-select {
    max-width: 200px;
}

.reports-tile {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 16px;
    border-radius: 16px;
    background-color: rgb(var(--v-theme-background));
}

.reports-spending-row {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto 72px;
    align-items: center;
    gap: 12px;
    width: 100%;
    min-height: 46px;
    padding: 6px 4px;
    text-align: start;
    background: transparent;
    border: 0;
    border-radius: 8px;
    color: inherit;
    font: inherit;
    cursor: pointer;
}

.reports-spending-row:hover {
    background-color: rgb(var(--v-theme-background));
}

.reports-spending-row:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
}

.reports-spending-main {
    min-width: 0;
}

.reports-spending-value {
    font-variant-numeric: tabular-nums;
    font-weight: 600;
}

.reports-spending-change {
    text-align: end;
}

.reports-flow-focus {
    padding: 4px;
    border-radius: 12px;
}

.reports-flow-focus:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: 2px;
}

.reports-weekday-chart {
    width: 100%;
    height: 280px;
}

.reports-monthly-chart .overview-monthly-chart-container {
    height: 220px;
}
</style>

<style scoped>
.reports-skeleton {
    border-radius: 16px;
}

.reports-flow--updating {
    opacity: 0.55;
    pointer-events: none;
}

.reports-grown :deep(.v-progress-linear__determinate) {
    animation: none;
}

@media (prefers-reduced-motion: no-preference) {
    .reports-flow {
        transition: opacity 160ms ease;
    }

    .reports-flow :deep(.v-progress-linear__determinate) {
        transition: width 500ms var(--ebk-ease-slide);
    }

    /* The folded comparisons rise after the cards above them. */
    html[data-ebk-nav='enter'] .reports-panels {
        animation: ebk-rise var(--ebk-rise-time) var(--ebk-ease-in) backwards;
        animation-delay: calc(var(--ebk-step, 0) * var(--ebk-step-gap));
    }
}
</style>
