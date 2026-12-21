// Plain-language help for the home layout editor (issue #163): a one-line description for every
// widget type (the text lives in the locale files) and the "this home will scroll" check.

import { OverviewWidgetType, type DesktopOverviewLayout } from '@/core/overview_layout.ts';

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
    [OverviewWidgetType.SafeToSpend]: 'overviewWidgetHelp.safeToSpend',
    [OverviewWidgetType.DailyInsights]: 'overviewWidgetHelp.dailyInsights'
};

// Same numbers the desktop dashboard uses to fit the layout in the window (see OverviewDashboard.vue).
const FIT_MIN_ROW_HEIGHT: number = 44;
const GAP: number = 16;
// Space the page keeps around the grid: top bar, paddings and the floating "Add Expense" button.
const PAGE_CHROME_HEIGHT: number = 170;

export function getDesktopOverviewRowCount(layout: DesktopOverviewLayout): number {
    return layout.widgets.reduce((rows, widget) => Math.max(rows, widget.y + widget.h), 0);
}

export function getDesktopOverviewFitRows(viewportHeight: number): number {
    const available = viewportHeight - PAGE_CHROME_HEIGHT;

    return Math.max(1, Math.floor((available + GAP) / (FIT_MIN_ROW_HEIGHT + GAP)));
}

// True when even the smallest row height cannot fit the layout in the window: the home will scroll.
export function willDesktopOverviewScroll(layout: DesktopOverviewLayout, viewportHeight: number): boolean {
    return getDesktopOverviewRowCount(layout) > getDesktopOverviewFitRows(viewportHeight);
}
