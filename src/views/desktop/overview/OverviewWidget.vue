<template>
    <account-balance-list-widget :loading="loading" :title="widgetTitle"
                                 :account-ids="widget.settings['accountIds'] as string[]"
                                 :item-count="widget.settings['itemCount'] as number"
                                 :sort-by="widget.settings['sortBy'] as string"
                                 :always-show-amount="widget.settings['alwaysShowAmount'] as boolean"
                                 :show-available-credit-for-credit-card="widget.settings['showAvailableCreditForCreditCard'] as boolean"
                                 v-if="widget.type === OverviewWidgetType.AccountBalanceList" />

    <account-unreconciled-transactions-widget :loading="loading" :title="widgetTitle"
                                              :account-ids="widget.settings['accountIds'] as string[]"
                                              :item-count="widget.settings['itemCount'] as number"
                                              :sort-by="widget.settings['sortBy'] as string"
                                              @refresh="emit('refresh', false)"
                                              v-else-if="widget.type === OverviewWidgetType.AccountUnreconciledTransactions" />

    <income-expense-trend-widget :loading="loading" :title="widgetTitle"
                                 :chart-type="widget.settings['chartType'] as number"
                                 :transaction-types="widget.settings['transactionTypes'] as number[]"
                                 :months="widget.settings['months'] as number"
                                 :smooth-curve="widget.settings['smoothCurve'] as boolean"
                                 :show-x-axis-labels="widget.settings['showXAxisLabels'] as boolean"
                                 :show-legend="widget.settings['showLegend'] as boolean"
                                 v-else-if="widget.type === OverviewWidgetType.IncomeExpenseTrend" />

    <net-assets-trend-widget :loading="loading" :title="widgetTitle" :months="widget.settings['months'] as number"
                             :smooth-curve="widget.settings['smoothCurve'] as boolean"
                             :show-x-axis-labels="widget.settings['showXAxisLabels'] as boolean"
                             :show-legend="widget.settings['showLegend'] as boolean"
                             v-else-if="widget.type === OverviewWidgetType.NetAssetsTrend" />

    <expense-category-ranking-widget :loading="loading" :title="widgetTitle"
                                      :date-type="widget.settings['dateRange'] as number"
                                      :category-level="widget.settings['categoryLevel'] as string"
                                      :item-count="widget.settings['itemCount'] as number"
                                      v-else-if="widget.type === OverviewWidgetType.ExpenseCategoryRanking" />

    <recent-transactions-widget :loading="loading" :title="widgetTitle"
                                :item-count="widget.settings['itemCount'] as number"
                                :account-ids="widget.settings['accountIds'] as string[]"
                                :category-ids="widget.settings['categoryIds'] as string[]"
                                :tag-filter="widget.settings['tagFilter'] as string"
                                :amount-filter="widget.settings['amountFilter'] as string"
                                :keyword="widget.settings['keyword'] as string"
                                @refresh="emit('refresh', false)"
                                v-else-if="widget.type === OverviewWidgetType.RecentTransactions" />

    <transaction-calendar-widget :loading="loading" :title="widgetTitle"
                                 :total-amount-type="widget.settings['totalAmountType'] as number"
                                 :transaction-types="widget.settings['transactionTypes'] as number[]"
                                 :show-alternate-date="widget.settings['showAlternateDate'] as boolean"
                                 :show-amount="widget.settings['showAmount'] as boolean"
                                 v-else-if="widget.type === OverviewWidgetType.TransactionCalendar" />

    <category-limits-widget :loading="loading" :title="widgetTitle"
                            :item-count="widget.settings['itemCount'] as number"
                            v-else-if="widget.type === OverviewWidgetType.CategoryLimits" />

    <safe-to-spend-widget :loading="loading" :title="widgetTitle"
                          v-else-if="widget.type === OverviewWidgetType.SafeToSpend" />

    <upcoming-payments-widget :loading="loading"
                              :title="widgetTitle" :item-count="5"
                              v-else-if="widget.type === OverviewWidgetType.UpcomingPayments" />

    <my-month-widget :loading="loading"
                     :title="widgetTitle"
                     v-else-if="widget.type === OverviewWidgetType.MonthSummary" />
</template>

<script setup lang="ts">
import { computed, provide } from 'vue';

import IncomeExpenseTrendWidget from './widgets/IncomeExpenseTrendWidget.vue';
import NetAssetsTrendWidget from './widgets/NetAssetsTrendWidget.vue';
import AccountBalanceListWidget from './widgets/AccountBalanceListWidget.vue';
import AccountUnreconciledTransactionsWidget from './widgets/AccountUnreconciledTransactionsWidget.vue';
import ExpenseCategoryRankingWidget from './widgets/ExpenseCategoryRankingWidget.vue';
import RecentTransactionsWidget from './widgets/RecentTransactionsWidget.vue';
import TransactionCalendarWidget from './widgets/TransactionCalendarWidget.vue';
import CategoryLimitsWidget from './widgets/CategoryLimitsWidget.vue';
import SafeToSpendWidget from './widgets/SafeToSpendWidget.vue';
import UpcomingPaymentsWidget from './widgets/UpcomingPaymentsWidget.vue';
import MyMonthWidget from './widgets/MyMonthWidget.vue';

import {
    type DesktopOverviewWidgetLayout,
    OverviewWidgetType
} from '@/core/overview_layout.ts';
import { WIDGET_HELP } from '@/lib/screen_help.ts';

const props = defineProps<{
    widget: DesktopOverviewWidgetLayout;
    loading: boolean;
}>();

const emit = defineEmits<{
    (e: 'refresh', force: boolean): void
}>();

// the header of the widget shows it as an "i"
provide('overviewWidgetHelp', WIDGET_HELP[props.widget.type]);

const widgetTitle = computed<string>(() => {
    const title = props.widget.settings['title'];
    return typeof title === 'string' ? title.trim() : '';
});
</script>
