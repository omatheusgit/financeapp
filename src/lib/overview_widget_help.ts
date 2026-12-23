// Plain-language help for the home layout editor (issue #163): a one-line description for every
// widget type (the text lives in the locale files).

import { OverviewWidgetType } from '@/core/overview_layout.ts';

export const OVERVIEW_WIDGET_DESCRIPTION_KEYS: Record<OverviewWidgetType, string> = {
    [OverviewWidgetType.AssetSummary]: 'overviewWidgetHelp.assetSummary',
    [OverviewWidgetType.AccountBalanceList]: 'overviewWidgetHelp.accountBalanceList',
    [OverviewWidgetType.AccountUnreconciledTransactions]: 'overviewWidgetHelp.accountUnreconciledTransactions',
    [OverviewWidgetType.CurrentMonthOverview]: 'overviewWidgetHelp.currentMonthOverview',
    [OverviewWidgetType.CurrentMonthExpenseProgress]: 'overviewWidgetHelp.currentMonthExpenseProgress',
    [OverviewWidgetType.PeriodIncomeExpense]: 'overviewWidgetHelp.periodIncomeExpense',
    [OverviewWidgetType.PeriodNetIncomeAndSavingsRate]: 'overviewWidgetHelp.periodNetIncomeAndSavingsRate',
    [OverviewWidgetType.IncomeExpenseTrend]: 'overviewWidgetHelp.incomeExpenseTrend',
    [OverviewWidgetType.NetAssetsTrend]: 'overviewWidgetHelp.netAssetsTrend',
    [OverviewWidgetType.ExpenseCategoryRanking]: 'overviewWidgetHelp.expenseCategoryRanking',
    [OverviewWidgetType.RecentTransactions]: 'overviewWidgetHelp.recentTransactions',
    [OverviewWidgetType.TransactionCalendar]: 'overviewWidgetHelp.transactionCalendar',
    [OverviewWidgetType.TransactionCalendarHeatmap]: 'overviewWidgetHelp.transactionCalendarHeatmap',
    [OverviewWidgetType.AddTransactionButton]: 'overviewWidgetHelp.addTransactionButton',
    [OverviewWidgetType.CategoryLimits]: 'overviewWidgetHelp.categoryLimits',
    [OverviewWidgetType.MonthSummary]: 'overviewWidgetHelp.monthSummary',
    [OverviewWidgetType.SafeToSpend]: 'overviewWidgetHelp.safeToSpend',
    [OverviewWidgetType.UpcomingPayments]: 'overviewWidgetHelp.upcomingPayments',
    [OverviewWidgetType.DailyInsights]: 'overviewWidgetHelp.dailyInsights'
};
