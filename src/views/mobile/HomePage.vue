<template>
    <f7-page ptr @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar class="home-navbar">
            <f7-nav-left class="home-navbar-brand">
                <img alt="" class="home-navbar-logo" :src="APPLICATION_LOGO_PATH" />
                <span class="home-greeting">{{ greeting }}</span>
            </f7-nav-left>
            <f7-nav-right>
                <f7-link :icon-f7="showAmountInHomePage ? 'eye' : 'eye_slash'"
                         :aria-label="showAmountInHomePage ? tt('Hide Values') : tt('Show Values')"
                         @click="showAmountInHomePage = !showAmountInHomePage"></f7-link>
                <f7-link icon-f7="chart_pie" href="/statistic/transaction" :aria-label="tt('Statistics')"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <new-login-banner mobile @error="showToast" />

        <install-prompt-card />

        <overview-dashboard :layout="layout" :loading="loading" @navigate="onNavigate" />

        <f7-block class="text-align-center home-customize-block">
            <f7-button small tonal round icon-f7="slider_horizontal_3" class="home-customize-button"
                       :text="tt('Customize')" @click="props.f7router.navigate('/settings/overview_layout')"></f7-button>
        </f7-block>

        <onboarding-popup @done="reloadOverviewData(true)" />

        <template #fixed>
            <main-tab-bar ref="tabBar" active="home" />
        </template>
    </f7-page>
</template>

<script setup lang="ts">
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import InstallPromptCard from '@/components/mobile/InstallPromptCard.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';
import OnboardingPopup from './finance/OnboardingPopup.vue';

import { ref, computed, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';
import { f7ready } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import type { PartialRecord } from '@/core/base.ts';
import {
    type MobileOverviewLayout,
    OverviewWidgetDataRequirement,
    MobileOverviewWidgetNavigationType
} from '@/core/overview_layout.ts';
import { MOBILE_OVERVIEW_WIDGET_DEFINITIONS, DEFAULT_MOBILE_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';
import { APPLICATION_LOGO_PATH } from '@/consts/asset.ts';

import {
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewUnreconciledTransactionAccountIds,
    getOverviewRecentTransactionsQueries,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    parseMobileOverviewLayout,
    isDailyInsightsOptedOut,
    withDailyInsightsWidgetMobile
} from '@/lib/overview_layout.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';
import { getShareCacheImageBlob } from '@/lib/cache.ts';
import logger from '@/lib/logger.ts';

type MainTabBarType = InstanceType<typeof MainTabBar>;

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt, formatPercentToLocalizedNumerals } = useI18n();
const { showToast } = useI18nUIComponents();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTemplatesStore = useTransactionTemplatesStore();
const overviewStore = useOverviewStore();
const financeLimitStatusStore = useFinanceLimitStatusStore();
const financeSafeToSpendStore = useFinanceSafeToSpendStore();
const financeCompanyStore = useFinanceCompanyStore();
const financeInsightsStore = useFinanceInsightsStore();

const tabBar = useTemplateRef<MainTabBarType>('tabBar');

const showAmountInHomePage = computed<boolean>({
    get: () => settingsStore.appSettings.showAmountInHomePage,
    set: (value) => settingsStore.setShowAmountInHomePage(value)
});

const greeting = computed<string>(() => {
    const hour = new Date().getHours();
    const salutation = hour < 12 ? tt('Good morning') : (hour < 18 ? tt('Good afternoon') : tt('Good evening'));
    const nickname = userStore.currentUserNickname;
    return nickname ? `${salutation}, ${nickname}` : salutation;
});

const loading = ref<boolean>(true);

const layout = computed<MobileOverviewLayout>(() => {
    try {
        return withDailyInsightsWidgetMobile(parseMobileOverviewLayout(settingsStore.appSettings.mobileOverviewPageLayout), isDailyInsightsOptedOut('mobile'));
    } catch (error) {
        logger.warn('failed to parse mobile overview page layout, fallback to default layout', error);
        return DEFAULT_MOBILE_OVERVIEW_LAYOUT;
    }
});

function init(): void {
    if (isUserLogined() && isUserUnlocked()) {
        loading.value = true;

        const promises: Promise<unknown>[] = [
            getShareCacheImageBlob(),
            accountsStore.loadAllAccounts({ force: false }),
            transactionCategoriesStore.loadAllCategories({ force: false }),
            transactionTemplatesStore.loadAllNormalTemplates({ force: false }),
            ...reloadOverviewData(false)
        ];

        Promise.all(promises).then(responses => {
            if (responses[0] && responses[0] instanceof Blob) {
                tabBar.value?.openReceiptRecognition(responses[0]);
            }

            loading.value = false;
            announceLimitAlerts();
        }).catch(error => {
            loading.value = false;

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }
}

// One toast per category and level, once per month: a limit that crossed 80% or 100%.
function announceLimitAlerts(): void {
    const texts = financeLimitStatusStore.consumeNewAlerts().slice(0, 3).map(alert => {
        const category = transactionCategoriesStore.allTransactionCategoriesMap[alert.categoryId];

        return tt(alert.level === 'exceeded' ? 'format.misc.limitAlertExceeded' : 'format.misc.limitAlertWarning', {
            category: category?.name ?? '',
            percent: formatPercentToLocalizedNumerals(alert.percent, 0, '<1')
        });
    });

    if (texts.length) {
        f7ready((f7) => {
            f7.toast.create({ text: texts.join('\n'), position: 'center', closeTimeout: 3500 }).open();
        });
    }
}

function reload(done?: () => void): void {
    const force = !!done;
    const promises: Promise<unknown>[] = reloadOverviewData(force);

    // Refetches only when a transaction made the balances stale: without this the account list
    // kept the old values until the page was opened again.
    promises.push(accountsStore.loadAllAccounts({ force: false }));

    Promise.all(promises).then(() => {
        done?.();
        announceLimitAlerts();

        if (force) {
            showToast('Data has been updated');
        }
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function reloadOverviewData(force: boolean): Promise<unknown>[] {
    const requirements: PartialRecord<OverviewWidgetDataRequirement, boolean> = getOverviewDataRequirements(layout.value, MOBILE_OVERVIEW_WIDGET_DEFINITIONS);
    const promises: Promise<unknown>[] = [];

    if (requirements[OverviewWidgetDataRequirement.TransactionOverview]) {
        promises.push(overviewStore.loadTransactionOverview({
            force: force,
            months: getOverviewTransactionOverviewMonths(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.AccountUnreconciledTransactionCounts]) {
        promises.push(overviewStore.loadTransactionUnreconciledCounts({
            force: force,
            accountIds: getOverviewUnreconciledTransactionAccountIds(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.TransactionCategoryStatistics]) {
        for (const dateType of getOverviewTransactionCategoryStatisticDateTypes(layout.value)) {
            promises.push(overviewStore.loadTransactionCategoryStatistics({
                force: force,
                dateType: dateType
            }));
        }
    }

    if (requirements[OverviewWidgetDataRequirement.AssetTrends]) {
        promises.push(overviewStore.loadTransactionAssetTrends({
            force: force,
            months: getOverviewAssetTrendMonths(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.RecentTransactions]) {
        promises.push(overviewStore.loadRecentTransactions({
            force: force,
            queries: getOverviewRecentTransactionsQueries(layout.value)
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.CurrentMonthTransactions]) {
        promises.push(overviewStore.loadCurrentMonthTransactions({
            force: force
        }));
    }

    if (requirements[OverviewWidgetDataRequirement.CategoryLimitStatus]) {
        promises.push(financeLimitStatusStore.loadCurrentMonthStatus());
    }

    if (requirements[OverviewWidgetDataRequirement.SafeToSpend]) {
        promises.push(financeSafeToSpendStore.loadSafeToSpend());
        promises.push(financeCompanyStore.loadCompanyAccounts());
    }

    if (requirements[OverviewWidgetDataRequirement.DailyInsights]) {
        promises.push(financeInsightsStore.loadDailyInsights());
    }

    if (requirements[OverviewWidgetDataRequirement.DailyTransactionAmounts]) {
        promises.push(overviewStore.loadTransactionDailyAmounts({
            force: force,
            months: getOverviewCalendarHeatmapMonths(layout.value)
        }));
    }

    return promises;
}

function onNavigate(type: MobileOverviewWidgetNavigationType, path?: string): void {
    if (type === MobileOverviewWidgetNavigationType.Url && path) {
        props.f7router.navigate(path);
    } else if (type === MobileOverviewWidgetNavigationType.AIClipboardTextRecognition) {
        tabBar.value?.addByRecognizingClipboardText();
    } else if (type === MobileOverviewWidgetNavigationType.AIImageRecognition) {
        tabBar.value?.openReceiptRecognition();
    }
}

function onPageAfterIn(): void {
    if (!loading.value) {
        reload();
    }
}

init();
</script>

<style>
.home-customize-block .home-customize-button {
    display: inline-flex;
    width: auto;
    padding-inline: 20px;
    text-transform: none;
}

.home-summary-card {
    background-color: var(--f7-color-yellow);
}

.home-summary-card .home-summary-month {
    font-size: 1.3em;
}

.home-summary-card .month-expense {
    font-size: 1.5em;
}

.home-summary-card .home-summary-misc > span:not(.text-income):not(.text-expense) {
    opacity: 0.72;
}

.home-summary-misc > span {
    margin-inline-end: 4px;
}

.home-summary-misc > span:last-child {
    margin-inline-end: 0;
}

.dark .home-summary-card {
    background-color: var(--f7-theme-color);
}

.dark .home-summary-card a {
    color: var(--f7-text-color);
    opacity: 0.6;
}

.overview-transaction-list .item-title > div {
    overflow: hidden;
    text-overflow: ellipsis;
}

.overview-transaction-list .item-after {
    max-width: 100%;
}

.overview-transaction-list .overview-transaction-footer {
    padding-top: 6px;
    font-size: var(--ebk-large-footer-font-size);
    /* The week range does not fit on one line on a phone: wrap it instead of cutting the end date. */
    white-space: normal;
}

.overview-transaction-list .overview-transaction-footer > span {
    margin-inline-end: 4px;
}

.overview-transaction-list .overview-transaction-amount {
    max-width: 100%;
}

.overview-transaction-list .overview-transaction-amount > div {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
}

.home-navbar .home-navbar-brand {
    display: inline-flex;
    align-items: center;
    gap: 8px;
}

.home-navbar .home-navbar-logo {
    width: 28px;
    height: 28px;
    flex: 0 0 auto;
    border-radius: 7px;
}

.home-navbar .home-greeting {
    font-size: 20px;
    font-weight: 700;
    letter-spacing: -0.01em;
    padding-inline-start: 4px;
    /* A long display name must not push the right icons off the screen. */
    max-width: calc(100vw - 150px);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
