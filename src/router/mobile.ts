import type { Router } from 'framework7/types';

import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';

import HomePage from '@/views/mobile/HomePage.vue';
import LoginPage from '@/views/mobile/LoginPage.vue';
import SignUpPage from '@/views/mobile/SignupPage.vue';
import UnlockPage from '@/views/mobile/UnlockPage.vue';

import TransactionListPage from '@/views/mobile/transactions/ListPage.vue';
import TransactionEditPage from '@/views/mobile/transactions/EditPage.vue';
import TransactionAmountFilterPage from '@/views/mobile/transactions/AmountFilterPage.vue';

import AccountListPage from '@/views/mobile/accounts/ListPage.vue';
import AccountEditPage from '@/views/mobile/accounts/EditPage.vue';
import AccountReconciliationStatementPage from '@/views/mobile/accounts/ReconciliationStatementPage.vue';
import AccountMoveAllTransactionsPage from '@/views/mobile/accounts/MoveAllTransactionsPage.vue';

import StatisticsTransactionPage from '@/views/mobile/statistics/TransactionPage.vue';
import StatisticsSettingsPage from '@/views/mobile/statistics/SettingsPage.vue';
import FinanceReportsPage from '@/views/mobile/finance/ReportsPage.vue';
import FinanceReviewPage from '@/views/mobile/finance/ReviewPage.vue';
import FinanceInstallmentsPage from '@/views/mobile/finance/InstallmentsPage.vue';
import FinanceBillsPage from '@/views/mobile/finance/BillsPage.vue';
import FinanceSubscriptionsPage from '@/views/mobile/finance/SubscriptionsPage.vue';
import FinanceProjectionPage from '@/views/mobile/finance/ProjectionPage.vue';
import FinanceNetWorthPage from '@/views/mobile/finance/NetWorthPage.vue';
import FinanceThirdPartyPage from '@/views/mobile/finance/ThirdPartyPage.vue';
import FinanceLimitsPage from '@/views/mobile/finance/LimitsPage.vue';
import FinanceTripsPage from '@/views/mobile/finance/TripsPage.vue';
import FinanceSavePage from '@/views/mobile/finance/SavePage.vue';
import FinanceInvestmentsPage from '@/views/mobile/finance/InvestmentsPage.vue';
import FinanceCurrentBalancePage from '@/views/mobile/finance/CurrentBalancePage.vue';
import FinanceAchievementsPage from '@/views/mobile/finance/AchievementsPage.vue';

import TextSizeSettingsPage from '@/views/mobile/settings/TextSizeSettingsPage.vue';
import PreferencesSettingsPage from '@/views/mobile/settings/PreferencesSettingsPage.vue';
import OverviewLayoutEditorPage from '@/views/mobile/overview/LayoutEditorPage.vue';
import ChartColorSchemeSettingsPage from '@/views/mobile/settings/ChartColorSchemeSettingsPage.vue';
import AccountCategoryDisplayOrderSettingsPage from '@/views/mobile/settings/AccountCategoryDisplayOrderSettingsPage.vue';
import ApplicationCloudSyncSettingsPage from '@/views/mobile/settings/ApplicationCloudSyncSettingsPage.vue';
import BrowserCacheSettingPage from '@/views/mobile/settings/BrowserCacheSettingPage.vue';
import AccountFilterSettingsPage from '@/views/mobile/settings/AccountFilterSettingsPage.vue';
import CategoryFilterSettingsPage from '@/views/mobile/settings/CategoryFilterSettingsPage.vue';
import TransactionTagFilterSettingsPage from '@/views/mobile/settings/TransactionTagFilterSettingsPage.vue';

import SettingsPage from '@/views/mobile/SettingsPage.vue';
import MenuOrganizePage from '@/views/mobile/MenuOrganizePage.vue';
import MenuAppPage from '@/views/mobile/MenuAppPage.vue';
import MenuAccountPage from '@/views/mobile/MenuAccountPage.vue';
import ApplicationLockPage from '@/views/mobile/ApplicationLockPage.vue';
import ExchangeRatesListPage from '@/views/mobile/exchangerates/ListPage.vue';
import ExchangeRatesUpdatePage from '@/views/mobile/exchangerates/UpdatePage.vue';
import AboutPage from '@/views/mobile/AboutPage.vue';

import UserProfilePage from '@/views/mobile/users/UserProfilePage.vue';
import DataManagementPage from '@/views/mobile/users/DataManagementPage.vue';
import TwoFactorAuthPage from '@/views/mobile/users/TwoFactorAuthPage.vue';
import SessionListPage from '@/views/mobile/users/SessionListPage.vue';

import CategoryAllPage from '@/views/mobile/categories/AllPage.vue';
import CategoryListPage from '@/views/mobile/categories/ListPage.vue';
import CategoryEditPage from '@/views/mobile/categories/EditPage.vue';
import CategoryPresetPage from '@/views/mobile/categories/PresetPage.vue';

import TagListPage from '@/views/mobile/tags/ListPage.vue';
import TagGroupListPage from '@/views/mobile/tags/GroupListPage.vue';

import TemplateListPage from '@/views/mobile/templates/ListPage.vue';
import ScheduledTransactionListPage from '@/views/mobile/schedules/ListPage.vue';

function asyncResolve(component: unknown): (ctx: Router.RouteCallbackCtx) => void {
    return function({ resolve }: { resolve: ({ component }: { component: unknown }) => void }): void {
        return resolve({
            component: component
        });
    } as unknown as (ctx: Router.RouteCallbackCtx) => void;
}

function checkLogin({ router, resolve, reject }: { router: Router.Router, resolve: () => void, reject: () => void }): void {
    if (!isUserLogined()) {
        reject();
        router.navigate('/login', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    if (!isUserUnlocked()) {
        reject();
        router.navigate('/unlock', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    resolve();
}

function checkLocked({ router, resolve, reject }: { router: Router.Router, resolve: () => void, reject: () => void }): void {
    if (!isUserLogined()) {
        reject();
        router.navigate('/login', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    if (isUserUnlocked()) {
        reject();
        router.navigate('/', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    resolve();
}

function checkNotLogin({ router, resolve, reject }: { router: Router.Router, resolve: () => void, reject: () => void }): void {
    if (isUserLogined() && !isUserUnlocked()) {
        reject();
        router.navigate('/unlock', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    if (isUserLogined()) {
        reject();
        router.navigate('/', {
            clearPreviousHistory: true,
            browserHistory: false
        });
        return;
    }

    resolve();
}

const routes: Router.RouteParameters[] = [
    {
        path: '/',
        async: asyncResolve(HomePage),
        beforeEnter: [checkLogin],
        options: {
            animate: false,
        }
    },
    {
        path: '/login',
        async: asyncResolve(LoginPage),
        beforeEnter: [checkNotLogin],
        options: {
            animate: false,
        }
    },
    {
        path: '/signup',
        async: asyncResolve(SignUpPage),
        beforeEnter: [checkNotLogin],
        options: {
            animate: false,
        }
    },
    {
        path: '/unlock',
        async: asyncResolve(UnlockPage),
        beforeEnter: [checkLocked],
        options: {
            animate: false,
        }
    },
    {
        path: '/transaction/list',
        async: asyncResolve(TransactionListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/transaction/filter/amount',
        async: asyncResolve(TransactionAmountFilterPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/transaction/add',
        async: asyncResolve(TransactionEditPage),
        beforeEnter: [checkLogin],
        // rises from the bottom as a sheet, styled in the page itself
        options: { transition: 'ebk-sheet' }
    },
    {
        path: '/transaction/edit',
        async: asyncResolve(TransactionEditPage),
        beforeEnter: [checkLogin],
        // rises from the bottom as a sheet, styled in the page itself
        options: { transition: 'ebk-sheet' }
    },
    {
        path: '/transaction/detail',
        async: asyncResolve(TransactionEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/account/list',
        async: asyncResolve(AccountListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/account/add',
        async: asyncResolve(AccountEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/account/edit',
        async: asyncResolve(AccountEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/account/reconciliation_statements',
        async: asyncResolve(AccountReconciliationStatementPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/account/move_all_transactions',
        async: asyncResolve(AccountMoveAllTransactionsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/statistic/transaction',
        async: asyncResolve(StatisticsTransactionPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/reports',
        async: asyncResolve(FinanceReportsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/review',
        async: asyncResolve(FinanceReviewPage),
        beforeEnter: [checkLogin]
    },
    {
        // the Planning screen gave way to the Menu (ADR-0022); old links still work
        path: '/finance',
        redirect: '/settings'
    },
    {
        path: '/finance/installments',
        async: asyncResolve(FinanceInstallmentsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/bills',
        async: asyncResolve(FinanceBillsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/subscriptions',
        async: asyncResolve(FinanceSubscriptionsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/projection',
        async: asyncResolve(FinanceProjectionPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/net-worth',
        async: asyncResolve(FinanceNetWorthPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/third-party',
        async: asyncResolve(FinanceThirdPartyPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/limits',
        async: asyncResolve(FinanceLimitsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/trips',
        async: asyncResolve(FinanceTripsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/goals',
        async: asyncResolve(FinanceSavePage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/investments',
        async: asyncResolve(FinanceInvestmentsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/finance/current-balance',
        async: asyncResolve(FinanceCurrentBalancePage),
        beforeEnter: [checkLogin]
    },
    {
        // savings boxes are part of "Guardar" (ADR-0022); old links still work
        path: '/finance/savings',
        redirect: '/finance/goals'
    },
    {
        path: '/finance/achievements',
        async: asyncResolve(FinanceAchievementsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/statistic/settings',
        async: asyncResolve(StatisticsSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/organize',
        async: asyncResolve(MenuOrganizePage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/app',
        async: asyncResolve(MenuAppPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/account',
        async: asyncResolve(MenuAccountPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/textsize',
        async: asyncResolve(TextSizeSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/filter/account',
        async: asyncResolve(AccountFilterSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/filter/category',
        async: asyncResolve(CategoryFilterSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/filter/tag',
        async: asyncResolve(TransactionTagFilterSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/preferences',
        async: asyncResolve(PreferencesSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/overview_layout',
        async: asyncResolve(OverviewLayoutEditorPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/chart_color_scheme',
        async: asyncResolve(ChartColorSchemeSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/account_category_display_order',
        async: asyncResolve(AccountCategoryDisplayOrderSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/sync',
        async: asyncResolve(ApplicationCloudSyncSettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings/browser_caches',
        async: asyncResolve(BrowserCacheSettingPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/settings',
        async: asyncResolve(SettingsPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/app_lock',
        async: asyncResolve(ApplicationLockPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/exchange_rates',
        async: asyncResolve(ExchangeRatesListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/exchange_rates/update',
        async: asyncResolve(ExchangeRatesUpdatePage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/about',
        async: asyncResolve(AboutPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/user/profile',
        async: asyncResolve(UserProfilePage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/user/data/management',
        async: asyncResolve(DataManagementPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/user/2fa',
        async: asyncResolve(TwoFactorAuthPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/user/sessions',
        async: asyncResolve(SessionListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/category/all',
        async: asyncResolve(CategoryAllPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/category/list',
        async: asyncResolve(CategoryListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/category/add',
        async: asyncResolve(CategoryEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/category/edit',
        async: asyncResolve(CategoryEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/category/preset',
        async: asyncResolve(CategoryPresetPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/tag/list',
        async: asyncResolve(TagListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/tag/group/list',
        async: asyncResolve(TagGroupListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/template/list',
        async: asyncResolve(TemplateListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/schedule/list',
        async: asyncResolve(ScheduledTransactionListPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/template/add',
        async: asyncResolve(TransactionEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '/template/edit',
        async: asyncResolve(TransactionEditPage),
        beforeEnter: [checkLogin]
    },
    {
        path: '(.*)',
        redirect: '/'
    }
];

export default routes;
