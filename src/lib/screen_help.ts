// The "i" of every screen and home block, computer and phone: which title and text each one shows.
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
    '/finance/third-party': { title: 'fiadoTitle', text: 'explain.screen.fiado' },
    '/finance/limits': { title: 'Limits', text: 'explain.limits' },
    '/finance/trips': { title: 'Trips', text: 'explain.screen.trips' },
    '/finance/goals': { title: 'navSave', text: 'explain.screen.save' },
    '/finance/achievements': { title: 'Achievements', text: 'explain.screen.achievements' },
    '/finance/investments': { title: 'Investments', text: 'explain.screen.investments' },
    '/finance/investments?1': { title: 'Investments', text: 'explain.screen.investments' },
    '/finance/investments?2': { title: 'Market', text: 'explain.screen.investmentsMarket' },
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

// the phone has its own routes
export const MOBILE_SCREEN_HELP: Record<string, ScreenHelpText> = {
    '/': { title: 'Home', text: 'explain.screen.home' },
    '/transaction/list': { title: 'Transactions', text: 'explain.screen.transactions' },
    '/transaction/list?1': { title: 'Calendar', text: 'explain.screen.calendar' },
    '/transaction/list?2': { title: 'Receipts', text: 'explain.screen.receipts' },
    '/transaction/filter/amount': { title: 'Filter Amount', text: 'explain.screen.amountFilter' },
    '/transaction/add': { title: 'Add Transaction', text: 'explain.screen.newTransaction' },
    '/transaction/edit': { title: 'Edit Transaction', text: 'explain.screen.editTransaction' },
    '/transaction/detail': { title: 'Transaction Detail', text: 'explain.screen.transactionDetail' },
    '/finance/review': { title: 'Review', text: 'explain.screen.review' },
    '/account/list': { title: 'Balances', text: 'explain.screen.accounts' },
    '/account/add': { title: 'Add Account', text: 'explain.screen.account' },
    '/account/edit': { title: 'Edit Account', text: 'explain.screen.account' },
    '/account/reconciliation_statements': { title: 'Reconciliation Statement', text: 'explain.screen.reconciliation' },
    '/account/move_all_transactions': { title: 'Move All Transactions', text: 'explain.screen.moveAll' },
    '/statistic/transaction': { title: 'Charts', text: 'explain.screen.charts' },
    '/statistic/settings': { title: 'Statistics Settings', text: 'explain.screen.statisticsSettings' },
    '/finance/reports': { title: 'Reports', text: 'explain.screen.reports' },
    '/finance/projection': { title: 'Projection', text: 'explain.screen.projection' },
    '/finance/net-worth': { title: 'Net worth', text: 'explain.screen.netWorth' },
    '/finance/bills': { title: 'Bills and statements', text: 'explain.screen.billsPhone' },
    '/finance/installments': { title: 'Installments', text: 'explain.screen.installments' },
    '/finance/subscriptions': { title: 'Subscriptions', text: 'explain.screen.subscriptions' },
    '/finance/third-party': { title: 'fiadoTitle', text: 'explain.screen.fiado' },
    '/finance/limits': { title: 'Spending limits', text: 'explain.limits' },
    '/finance/trips': { title: 'Trips', text: 'explain.screen.trips' },
    '/finance/goals': { title: 'navSave', text: 'explain.screen.save' },
    '/finance/achievements': { title: 'Achievements', text: 'explain.screen.achievements' },
    '/finance/investments': { title: 'Investments', text: 'explain.screen.investments' },
    '/finance/investments?1': { title: 'Investments', text: 'explain.screen.investments' },
    '/settings': { title: 'Menu', text: 'explain.screen.menu' },
    '/settings/organize': { title: 'Organize', text: 'explain.screen.menuOrganize' },
    '/settings/app': { title: 'Application', text: 'explain.screen.menuApp' },
    '/settings/account': { title: 'You', text: 'explain.screen.menuAccount' },
    '/finance/current-balance': { title: 'currentBalance.title', text: 'explain.screen.currentBalance' },
    '/settings/textsize': { title: 'Text Size', text: 'explain.screen.textSize' },
    '/settings/filter/account': { title: 'Accounts', text: 'explain.screen.accountFilter' },
    '/settings/filter/category': { title: 'Transaction Categories', text: 'explain.screen.categoryFilter' },
    '/settings/filter/tag': { title: 'Transaction Tags', text: 'explain.screen.tagFilter' },
    '/settings/preferences': { title: 'Preferences', text: 'explain.screen.preferences' },
    '/settings/overview_layout': { title: 'Customize', text: 'explain.screen.customize' },
    '/settings/chart_color_scheme': { title: 'Chart Color Scheme', text: 'explain.screen.chartColors' },
    '/settings/account_category_display_order': { title: 'Account Category Order', text: 'explain.screen.accountOrder' },
    '/settings/sync': { title: 'Settings Sync', text: 'explain.screen.sync' },
    '/settings/browser_caches': { title: 'Browser Cache Management', text: 'explain.screen.cache' },
    '/app_lock': { title: 'Application Lock', text: 'explain.screen.appLock' },
    '/exchange_rates': { title: 'Exchange Rates Data', text: 'explain.screen.rates' },
    '/exchange_rates/update': { title: 'Update User Custom Exchange Rate', text: 'explain.screen.ratesUpdate' },
    '/about': { title: 'About', text: 'explain.screen.about' },
    '/user/profile': { title: 'User Profile', text: 'explain.screen.profile' },
    '/user/data/management': { title: 'Data Management', text: 'explain.screen.data' },
    '/user/2fa': { title: 'Two-Factor Authentication', text: 'explain.screen.twoFactor' },
    '/user/sessions': { title: 'Device & Sessions', text: 'explain.screen.sessions' },
    '/category/all': { title: 'Transaction Categories', text: 'explain.screen.categories' },
    '/category/list': { title: 'Transaction Categories', text: 'explain.screen.categories' },
    '/category/add': { title: 'Category', text: 'explain.screen.category' },
    '/category/edit': { title: 'Category', text: 'explain.screen.category' },
    '/category/preset': { title: 'Preset Categories', text: 'explain.screen.categoryPreset' },
    '/tag/list': { title: 'Transaction Tags', text: 'explain.screen.tags' },
    '/tag/group/list': { title: 'Change Group Display Order', text: 'explain.screen.tagGroups' },
    '/template/list': { title: 'Transaction Templates', text: 'explain.screen.templates' },
    '/schedule/list': { title: 'Scheduled Transactions', text: 'explain.screen.schedules' },
    '/template/add': { title: 'Transaction Templates', text: 'explain.screen.template' },
    '/template/edit': { title: 'Transaction Templates', text: 'explain.screen.template' }
};

export const WIDGET_HELP: Partial<Record<OverviewWidgetType, string>> = {
    [OverviewWidgetType.AssetSummary]: 'explain.screen.netWorth',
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

export function getScreenHelp(path: string, pageType?: string, screens = SCREEN_HELP): ScreenHelpText | undefined {
    return screens[pageType && pageType !== '0' ? `${path}?${pageType}` : path];
}
