<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiCalendarWeek" class="me-2" />
                                <span>{{ tt('Compare days') }}</span>
                                <v-btn density="compact" color="default" variant="text" class="ms-2"
                                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload">
                                    <template #loader>
                                        <v-progress-circular indeterminate size="20"/>
                                    </template>
                                    <v-icon :icon="mdiRefresh" size="24" />
                                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                                </v-btn>
                                <v-spacer/>
                                <v-select density="compact" variant="outlined" hide-details class="reports-period-select"
                                          item-title="displayName" item-value="type"
                                          :disabled="loading" :items="weekCountOptions" v-model="weekCount" />
                            </div>
                        </template>

                        <v-card-text>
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
                                     :update-options="{ notMerge: true }" @click="clickWeekdayChart" />
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12" md="5">
                    <v-card :title="tt('Day against day')">
                        <v-card-text>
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
                    </v-card>
                </v-col>

                <v-col cols="12" md="7">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiCalendarMonth" class="me-2" />
                                <span>{{ tt('Month by month') }}</span>
                                <v-spacer/>
                                <v-btn density="comfortable" variant="text" :prepend-icon="mdiDownload" :disabled="loading || !monthlyTotals.length"
                                       @click="exportMonthlyCsv">{{ tt('Export CSV') }}</v-btn>
                            </div>
                        </template>

                        <monthly-income-and-expense-chart class="reports-monthly-chart" :data="monthlyChartData"
                                                          :is-dark-mode="isDarkMode" :loading="loading" :disabled="loading"
                                                          :enable-click-item="false" :chart-type="TrendChartType.Column.type"
                                                          :transaction-types="[ TransactionType.Income, TransactionType.Expense ]" />

                        <v-table density="compact" class="table-striped">
                            <thead>
                            <tr>
                                <th>{{ tt('Month') }}</th>
                                <th class="text-right">{{ tt('Inflows') }}</th>
                                <th class="text-right">{{ tt('Outflows') }}</th>
                                <th class="text-right">{{ tt('Left over') }}</th>
                                <th class="text-right">{{ tt('Outflows vs previous month') }}</th>
                            </tr>
                            </thead>
                            <tbody>
                            <tr :key="month.month" v-for="month in reversedMonthlyTotals">
                                <td>{{ formatMonth(month.month) }}</td>
                                <td class="text-right text-no-wrap">{{ formatAmount(month.income) }}</td>
                                <td class="text-right text-no-wrap">{{ formatAmount(month.expense) }}</td>
                                <td class="text-right text-no-wrap" :class="{ 'text-error': month.net.isNegative() }">{{ formatAmount(month.net) }}</td>
                                <td class="text-right" :class="changeClass(month.expenseChangePercent)">{{ formatChange(month.expenseChangePercent) }}</td>
                            </tr>
                            </tbody>
                        </v-table>
                    </v-card>
                </v-col>

                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiChartSankey" class="me-2" />
                                <span>{{ tt('Flow') }}</span>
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
                                        <span class="text-headline-small font-weight-bold">{{ formatCentavos(flow.incomeTotal - flow.expenseTotal) }}</span>
                                    </div>
                                </v-col>
                            </v-row>

                            <div class="reports-flow-focus" tabindex="0" role="group" :aria-label="tt('Flow')" @keydown="onFlowKeydown">
                                <v-progress-linear indeterminate class="mt-4" v-if="flowLoading" />
                                <p class="text-body-medium text-error mt-4" v-else-if="flowFailed">{{ tt('Could not load the flow of this month.') }}</p>
                                <p class="text-body-medium mt-4" v-else-if="!flowSankeyItems.length">{{ tt('No income or spending in this month.') }}</p>
                                <template v-else>
                                    <p class="text-body-small mt-4 mb-2">{{ tt('Each category is paid by the income sources in proportion to what each one brought in. Click a category or a flow to open its entries.') }}</p>
                                    <transition name="reports-period" appear>
                                        <account-and-category-sankey-chart class="reports-flow-chart" :items="flowSankeyItems"
                                                                           :enable-click-item="true" @click="clickFlow" />
                                    </transition>
                                </template>
                            </div>
                        </v-card-text>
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
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiCreditCardOutline" class="me-2" />
                                <span>{{ tt('Cards') }}</span>
                            </div>
                        </template>

                        <v-card-text>
                            <p class="text-body-medium" v-if="!cards.length">{{ tt('No credit cards yet') }}</p>
                            <v-row v-else>
                                <v-col cols="12" sm="6" md="4" :key="card.account.id" v-for="card in cards">
                                    <div class="reports-tile">
                                        <div class="d-flex align-center">
                                            <span class="ebk-tone-badge ebk-tone-badge--sm" :class="`ebk-tone--${getAccountTone()}`">
                                                <ItemIcon size="1.5rem" :icon-type="getAccountIconType(card.account.iconType)"
                                                          :icon-id="card.account.icon" />
                                            </span>
                                            <span class="text-title-medium text-truncate ms-2">{{ card.account.name }}</span>
                                        </div>
                                        <v-progress-linear rounded height="6" class="ebk-bar mt-2"
                                                           :color="(card.usage.usedPercent ?? 0) > 100 ? 'error' : (card.usage.usedPercent ?? 0) >= 80 ? 'warning' : 'primary'"
                                                           :model-value="Math.min(card.usage.usedPercent ?? 0, 100)" />
                                        <div class="d-flex text-body-small mt-1">
                                            <span>{{ tt('Used') }}: <b>{{ formatAmount(card.usage.used, card.currency) }}</b></span>
                                            <v-spacer />
                                            <span v-if="card.usage.available">{{ tt('Limit') }}: {{ formatAmount(card.limit, card.currency) }}</span>
                                        </div>
                                        <template v-if="card.bills">
                                            <v-divider class="my-3" />
                                            <div class="d-flex text-body-small" v-if="card.bills.open">
                                                <span>{{ tt('Bill open') }}: <b>{{ formatCentavos(card.bills.open.amount, card.currency) }}</b></span>
                                                <v-spacer />
                                                <span>{{ tt('format.misc.billDueOn', { date: formatUnixDate(card.bills.open.dueUnixTime) }) }}</span>
                                            </div>
                                            <div class="d-flex text-body-small mt-1" v-if="card.bills.lastClosed">
                                                <span>{{ tt('Last bill') }}: <b>{{ formatCentavos(card.bills.lastClosed.amount, card.currency) }}</b>
                                                    <span :class="changeClass(card.bills.lastClosedChangePercent)" v-if="card.bills.lastClosedChangePercent !== null"> ({{ formatChange(card.bills.lastClosedChangePercent) }})</span>
                                                </span>
                                                <v-spacer />
                                                <v-chip size="x-small" :color="card.bills.lastClosed.overdue ? 'error' : card.bills.lastClosed.status === 'paid' ? 'success' : 'warning'">
                                                    {{ getBillStatusName(card.bills.lastClosed.status, card.bills.lastClosed.overdue) }}
                                                </v-chip>
                                            </div>
                                            <div class="reports-bill-bars mt-3">
                                                <div class="reports-bill-bar-column" :key="`${statement.year}-${statement.month}`" v-for="statement in card.bills.statements">
                                                    <div class="reports-bill-bar-track">
                                                        <div class="reports-bill-bar" :class="{ 'reports-bill-bar-open': statement.status === 'open' }"
                                                             :style="{ height: billBarHeight(card.bills.statements, statement.amount) + '%', backgroundColor: 'rgb(var(--v-theme-primary))' }"></div>
                                                    </div>
                                                    <span class="text-label-small">{{ formatBillMonth(statement.year, statement.month) }}</span>
                                                    <v-tooltip activator="parent">{{ formatBillMonth(statement.year, statement.month) }}: {{ formatCentavos(statement.amount, card.currency) }} · {{ getBillStatusName(statement.status, statement.overdue) }}</v-tooltip>
                                                </div>
                                            </div>
                                            <div class="text-body-small mt-1" v-if="card.bills.averageClosed !== null">{{ tt('Average bill') }}: {{ formatCentavos(card.bills.averageClosed, card.currency) }}</div>
                                        </template>
                                        <router-link class="text-body-small mt-2" to="/finance/bills" v-else-if="!cardStatementsFailed">{{ tt('Set closing and due days to see bills') }}</router-link>
                                    </div>
                                </v-col>
                            </v-row>
                        </v-card-text>
                    </v-card>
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
import AccountAndCategorySankeyChart from '@/components/desktop/AccountAndCategorySankeyChart.vue';
import CategoryDrillDialog from '@/components/desktop/CategoryDrillDialog.vue';

import { computed, useTemplateRef } from 'vue';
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
import { getCategoryTone, getAccountTone } from '@/lib/tone.ts';
import { CategoryType } from '@/core/category.ts';
import { getYearMonthFirstUnixTime } from '@/lib/datetime.ts';
import { getMonthDeltaOfKey } from '@/lib/category_drill.ts';
import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';

import {
    mdiRefresh,
    mdiCalendarWeek,
    mdiCalendarMonth,
    mdiDownload,
    mdiChartSankey,
    mdiCreditCardOutline,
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
    cards,
    cardStatementsFailed,
    categoryRows,
    categoryRowsLoading,
    flowMonth,
    flowMonthOptions,
    flow,
    flowSankeyItems,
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
    formatUnixDate,
    formatCentavos,
    formatBillMonth,
    getBillStatusName,
    exportMonthlyCsv,
    loadData
} = useReportsPageBase(() => theme.global.name.value === ThemeType.Dark);

const snackbar = useTemplateRef<SnackBarType>('snackbar');
const drillDialog = useTemplateRef<InstanceType<typeof CategoryDrillDialog>>('drillDialog');

const isDarkMode = computed<boolean>(() => theme.global.name.value === ThemeType.Dark);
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

function billBarHeight(statements: { amount: number }[], amount: number): number {
    const max = Math.max(0, ...statements.map(statement => statement.amount));
    return max > 0 ? Math.max(2, Math.round(Math.max(0, amount) / max * 100)) : 2;
}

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

function clickFlow(sourceType: 'account' | 'category', sourceId: string, targetType?: 'account' | 'category', targetId?: string): void {
    const target = sourceType === 'category' && targetType === 'category' ? targetId : undefined;
    const request = sourceType === 'category' ? getFlowDrillRequest(sourceId, target) : null;

    // spending categories open their breakdown; income sources and the left over still open the list
    if (request && drillDialog.value) {
        drillDialog.value.open(request);
        return;
    }

    const route = sourceType === 'category' ? getFlowListRoute(sourceId, target) : null;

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

.reports-bill-bars {
    display: flex;
    gap: 6px;
    align-items: flex-end;
}

.reports-bill-bar-column {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;
}

.reports-bill-bar-track {
    width: 100%;
    height: 56px;
    display: flex;
    align-items: flex-end;
}

.reports-bill-bar {
    width: 100%;
    border-radius: 4px 4px 0 0;
}

.reports-bill-bar-open {
    opacity: 0.45;
}

.reports-flow-chart.account-category-sankey-chart-container {
    height: 460px;
}

.reports-flow-focus {
    padding: 4px;
    border-radius: 12px;
}

.reports-flow-focus:focus-visible {
    outline: 2px solid rgb(var(--v-theme-primary));
    outline-offset: 2px;
}

.reports-period-enter-active,
.reports-period-leave-active {
    transition: opacity 180ms ease, transform 180ms ease;
}

.reports-period-enter-from,
.reports-period-leave-to {
    opacity: 0;
    transform: translateY(6px);
}

@media (prefers-reduced-motion: reduce) {
    .reports-period-enter-active,
    .reports-period-leave-active {
        transition: none;
    }
}

.reports-weekday-chart {
    width: 100%;
    height: 280px;
}

.reports-monthly-chart .overview-monthly-chart-container {
    height: 220px;
}
</style>
