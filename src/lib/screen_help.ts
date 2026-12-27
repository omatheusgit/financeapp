// The "i" of every computer screen and home block: which title and text each one shows.
// A new screen or block needs its line here; `__tests__/screen_help.test.ts` fails without it.
import { OverviewWidgetType } from '@/core/overview_layout.ts';

export interface ScreenHelpText {
    // locale keys
    readonly title: string;
    readonly text: string;
}

// keyed by route; the views of the transaction list add their page type
export const SCREEN_HELP: Record<string, ScreenHelpText> = {
    '/': { title: 'Home', text: 'explain.screen.home' },
    '/overview/edit': { title: 'Customize', text: 'explain.screen.customize' },
    '/transaction/list': { title: 'Transactions', text: 'explain.screen.transactions' },
    '/transaction/list?1': { title: 'Calendar', text: 'explain.screen.calendar' },
    '/transaction/list?2': { title: 'Receipts', text: 'explain.screen.receipts' },
    '/finance/review': { title: 'Review', text: 'explain.screen.review' },
    '/account/list': { title: 'Balances', text: 'explain.screen.accounts' },
    '/finance/net-worth': { title: 'Net worth', text: 'explain.screen.netWorth' },
    '/finance/bills': { title: 'Bills and statements', text: 'explain.screen.bills' },
    '/finance/installments': { title: 'Installments', text: 'explain.screen.installments' },
    '/finance/subscriptions': { title: 'Subscriptions', text: 'explain.screen.subscriptions' },
    '/finance/third-party': { title: 'To receive back', text: 'explain.screen.thirdParty' },
    '/finance/limits': { title: 'Limits', text: 'explain.limits' },
    '/finance/trips': { title: 'Trips', text: 'explain.screen.trips' },
    '/finance/goals': { title: 'Goals', text: 'explain.goals' },
    '/finance/savings': { title: 'Savings boxes', text: 'explain.screen.savings' },
    '/finance/achievements': { title: 'Achievements', text: 'explain.screen.achievements' },
    '/finance/reports': { title: 'Reports', text: 'explain.screen.reports' },
    '/finance/projection': { title: 'Projection', text: 'explain.screen.projection' },
    '/statistics/transaction': { title: 'Charts', text: 'explain.screen.charts' },
    '/settings/user/basic': { title: 'User Profile', text: 'explain.screen.profile' },
    '/settings/user/security': { title: 'Security', text: 'explain.screen.security' },
    '/settings/user/two_factor': { title: 'Two-Factor Authentication', text: 'explain.screen.twoFactor' },
    '/category/list': { title: 'Transaction Categories', text: 'explain.screen.categories' },
    '/tag/list': { title: 'Transaction Tags', text: 'explain.screen.tags' },
    '/template/list': { title: 'Transaction Templates', text: 'explain.screen.templates' },
    '/schedule/list': { title: 'Scheduled Transactions', text: 'explain.screen.schedules' },
    '/custom_icon/list': { title: 'Custom Icons', text: 'explain.screen.icons' },
    '/presets/import/list': { title: 'Import Presets', text: 'explain.screen.presets' },
    '/settings/user/data_management': { title: 'Data Management', text: 'explain.screen.data' },
    '/settings/preferences': { title: 'Preferences', text: 'explain.screen.preferences' },
    '/settings/application_lock': { title: 'Application Lock', text: 'explain.screen.appLock' },
    '/settings/statistics': { title: 'Statistics Settings', text: 'explain.screen.statisticsSettings' },
    '/settings/cloud_sync': { title: 'Settings Sync', text: 'explain.screen.sync' },
    '/exchange_rate': { title: 'Exchange Rates Data', text: 'explain.screen.rates' },
    '/insights/explorer': { title: 'Insights Explorer', text: 'explain.screen.insights' },
    '/settings/browser_cache': { title: 'Browser Cache Management', text: 'explain.screen.cache' },
    '/settings/developer_tools': { title: 'Developer Tools', text: 'explain.screen.developer' }
};

export const WIDGET_HELP: Partial<Record<OverviewWidgetType, string>> = {
    [OverviewWidgetType.SafeToSpend]: 'explain.safeToSpend',
    [OverviewWidgetType.UpcomingPayments]: 'explain.block.upcoming',
    [OverviewWidgetType.CategoryLimits]: 'explain.block.widgetLimits',
    [OverviewWidgetType.MonthSummary]: 'explain.block.myMonth',
    [OverviewWidgetType.AccountBalanceList]: 'explain.block.balances',
    [OverviewWidgetType.RecentTransactions]: 'explain.block.recent',
    [OverviewWidgetType.AccountUnreconciledTransactions]: 'explain.block.unreconciled',
    [OverviewWidgetType.IncomeExpenseTrend]: 'explain.block.trend',
    [OverviewWidgetType.NetAssetsTrend]: 'explain.block.netWorthTrend',
    [OverviewWidgetType.ExpenseCategoryRanking]: 'explain.block.ranking',
    [OverviewWidgetType.TransactionCalendar]: 'explain.block.widgetCalendar'
};

export function getScreenHelp(path: string, pageType?: string): ScreenHelpText | undefined {
    return SCREEN_HELP[pageType && pageType !== '0' ? `${path}?${pageType}` : path];
}
