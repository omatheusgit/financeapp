<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12" class="pb-0" v-if="hasCompanyAccount">
                    <v-btn-toggle mandatory density="comfortable" variant="outlined" color="primary" divided data-tour="report-scope"
                                  :aria-label="tt('Whose money')" :model-value="scope" @update:model-value="chooseScope">
                        <v-btn :value="option.value" :key="option.value" v-for="option in scopeOptions">{{ option.name }}</v-btn>
                    </v-btn-toggle>
                    <p class="text-body-small reports-company-note mt-2">{{ scopeNote }}</p>
                </v-col>
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div data-tour="page-title" class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiChartBar" class="me-2" />
                                <span>{{ tt('Inflows and outflows') }}</span>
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
                            <div class="reports-totals reports-flow-focus" :class="{ 'reports-flow--updating': flowLoading }" :aria-busy="flowLoading"
                                 tabindex="0" role="group" :aria-label="tt('Inflows and outflows')" @keydown="onFlowKeydown" v-else>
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

                                <div class="reports-withdrawals mt-4" v-if="scope === 'company' && monthWithdrawals.length">
                                    <div class="d-flex justify-space-between" :key="item.categoryId" v-for="item in monthWithdrawals">
                                        <span>{{ getWithdrawalName(item.categoryId) }}</span>
                                        <b>{{ formatCentavos(item.cents) }}</b>
                                    </div>
                                    <div class="d-flex justify-space-between">
                                        <span>{{ tt('Stayed in the company') }}</span>
                                        <b :class="{ 'text-error': monthKept < 0 }">{{ formatCentavos(monthKept) }}</b>
                                    </div>
                                </div>
                                <router-link class="reports-owed d-flex justify-space-between align-center mt-4" to="/finance/third-party" v-if="owedToShow">
                                    <span>
                                        <span class="d-block">{{ tt('Owed to you') }}</span>
                                        <span class="d-block text-body-small text-medium-emphasis">{{ tt('Open today, whatever the period') }}</span>
                                    </span>
                                    <b class="text-no-wrap">{{ formatCentavos(owedToShow.cents, owedToShow.currency) }}</b>
                                </router-link>
                                <p class="text-body-large font-weight-medium mt-4" v-if="!flowFailed">{{ spendingSentence }}</p>
                                <v-btn class="px-0 mt-1" variant="text" color="primary" @click="goToBuilder">{{ tt('Want to ask something else? Build your own') }}</v-btn>
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiChartDonut" class="me-2" />
                                <span>{{ tt('Where the money went') }}</span>
                            </div>
                        </template>

                        <v-card-text>
                            <v-skeleton-loader class="reports-skeleton" type="list-item-avatar@4" v-if="!flowShown && (loading || flowLoading)" />
                            <div class="reports-flow" :class="{ 'reports-flow--updating': flowLoading, 'reports-grown': grown }" :aria-busy="flowLoading" v-else>
                                <div class="reports-flow-focus" tabindex="0" role="group" :aria-label="tt('Where the money went')" @keydown="onFlowKeydown">
                                    <p class="text-body-medium text-error" v-if="flowFailed">{{ tt('Could not load the flow of this month.') }}</p>
                                    <p class="text-body-medium" v-else-if="!spendingRows.length">{{ tt('No spending in this month.') }}</p>
                                    <template v-else>
                                        <p class="text-body-small text-medium-emphasis mb-1">{{ comparisonText }}</p>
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
                                        <p class="text-body-small text-medium-emphasis mt-2">{{ tt('The category you click is also chosen in "Build your own".') }}</p>
                                    </template>
                                </div>
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12" ref="builderBlock">
                    <report-builder-card :builder="builder" :loading="loading" />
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

                        <v-card-text class="text-body-small text-medium-emphasis py-2" v-if="monthlyTotals.length > 1">
                            {{ runningMonthHint }}
                        </v-card-text>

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
                                <div class="reports-withdrawals mt-4" v-if="businessWithdrawals.length">
                                    <div class="d-flex justify-space-between" :key="item.categoryId" v-for="item in businessWithdrawals">
                                        <span>{{ getWithdrawalName(item.categoryId) }}</span>
                                        <b>{{ formatCentavos(item.cents) }}</b>
                                    </div>
                                    <div class="d-flex justify-space-between">
                                        <span>{{ tt('Stayed in the company') }}</span>
                                        <b :class="{ 'text-error': businessKept < 0 }">{{ formatCentavos(businessKept) }}</b>
                                    </div>
                                </div>
                                <p class="text-body-medium mt-4" v-if="business.proLabore">{{ tt('Pro-labore received') }}: <b>{{ formatCentavos(business.proLabore) }}</b></p>
                                <p class="text-body-small mt-2">{{ tt('Counts the company account and the “Empresa”, DAS and pro-labore categories. Transfers to your accounts are shown apart.') }}</p>
                            </template>
                        </v-card-text>
                    </v-card>
                </v-col>

                <v-col cols="12">
                    <v-expansion-panels class="reports-panels" multiple>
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
import ReportBuilderCard from '@/components/desktop/ReportBuilderCard.vue';

import { computed, onBeforeUnmount, ref, useTemplateRef, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';
import { useReportsPageBase } from '@/views/base/finance/ReportsPageBase.ts';
import { useReportBuilder } from '@/views/base/finance/ReportBuilderBase.ts';

import { ThemeType } from '@/core/theme.ts';
import { TrendChartType } from '@/core/statistics.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { ReportScope } from '@/lib/finance_reports.ts';
import type { TransactionMonthlyIncomeAndExpenseData } from '@/models/transaction.ts';

import { getCategoryTone } from '@/lib/tone.ts';
import { CategoryType } from '@/core/category.ts';
import { getYearMonthFirstUnixTime } from '@/lib/datetime.ts';
import { getMonthDeltaOfKey } from '@/lib/category_drill.ts';
import { getCategoryIconType } from '@/lib/icon.ts';

import {
    mdiRefresh,
    mdiCalendarMonth,
    mdiDownload,
    mdiChartBar,
    mdiChartDonut,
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
    hasCompanyAccount,
    scope,
    scopeNote,
    scopeOptions,
    setScope,
    getScopeAmountsFilter,
    monthWithdrawals,
    monthKept,
    businessWithdrawals,
    businessKept,
    getWithdrawalName,
    today,
    minDate,
    firstDate,
    secondDate,
    amountColors,
    firstDayTotals,
    secondDayTotals,
    hasDateOutsideHistory,
    dayAgainstDayText,
    monthlyTotals,
    runningMonthHint,
    hasPaymentMonths,
    showPaymentMonth,
    unconfiguredCardPurchases,
    owedToShow,
    getPaymentMonthAmount,
    categoryRows,
    categoryRowsLoading,
    flowMonth,
    flowMonthOptions,
    flow,
    spendingRows,
    comparisonText,
    spendingSentence,
    dailyTotals,
    topCategoryIds,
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

const builder = useReportBuilder({ today, minDate, dailyTotals, topCategoryIds, formatAmount, formatMonth, formatDate, getScopeAmountsFilter });
const builderBlock = useTemplateRef<{ $el: HTMLElement }>('builderBlock');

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

function changeClass(percent: number | null): string {
    if (percent === null || percent === 0) {
        return '';
    }

    // more spending is bad, less spending is good
    return percent > 0 ? 'text-error' : 'text-success';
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

    builder.selectCategory(categoryId);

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

function goToBuilder(): void {
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    builderBlock.value?.$el.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth' });
}

function onFlowKeydown(event: KeyboardEvent): void {
    const delta = getMonthDeltaOfKey(event.key);

    if (delta && !event.altKey && !event.ctrlKey && !event.metaKey && shiftFlowMonth(delta)) {
        event.preventDefault();
    }
}

function chooseScope(value: ReportScope): void {
    setScope(value).catch(error => {
        if (!error.processed) {
            snackbar.value?.showError(error);
        }
    });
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

.reports-withdrawals,
.reports-owed {
    max-width: 420px;
}

.reports-owed {
    gap: 16px;
    padding: 12px 16px;
    border-radius: 16px;
    background-color: rgb(var(--v-theme-background));
    color: inherit;
    text-decoration: none;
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
    .reports-totals,
    .reports-flow {
        transition: opacity 160ms ease;
    }

    .reports-flow :deep(.v-progress-linear__determinate) {
        transition: width 500ms var(--ebk-ease-slide);
    }
}
</style>
