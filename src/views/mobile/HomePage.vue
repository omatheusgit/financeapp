<template>
    <!-- the two marks of lib/ui/mobile_motion.ts: nothing rises and no bar grows again -->
    <f7-page ptr :data-ebk-entered="seen ? '' : undefined" :data-ebk-left="seen ? '' : undefined"
             @ptr:refresh="reload" @page:afterin="onPageAfterIn">
        <f7-navbar class="home-navbar">
            <f7-nav-left class="home-navbar-brand">
                <span class="home-greeting">{{ greeting }}</span>
            </f7-nav-left>
            <f7-nav-right>
                <screen-help path="/" />
                <f7-link :icon-f7="showAmountInHomePage ? 'eye' : 'eye_slash'"
                         :aria-label="showAmountInHomePage ? tt('Hide Values') : tt('Show Values')"
                         @click="showAmountInHomePage = !showAmountInHomePage"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <new-login-banner mobile @error="showToast" />

        <install-prompt-card />

        <daily-strip />

        <loan-reminder-card ref="loanReminder" @received="reload()" />
        <investment-notice-card ref="maturityNotice" />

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

<script lang="ts">
// The home is the screen opened most, and the bottom bar makes a new one on every visit:
// it builds itself once per app load, then it is simply there.
let homeShown = false;
</script>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import InstallPromptCard from '@/components/mobile/InstallPromptCard.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';
import DailyStrip from './overview/DailyStrip.vue';
import OnboardingPopup from './finance/OnboardingPopup.vue';
import LoanReminderCard from './finance/LoanReminderCard.vue';
import InvestmentNoticeCard from './finance/InvestmentNoticeCard.vue';

import { ref, computed, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';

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
import { useFinanceUpcomingStore } from '@/stores/financeUpcoming.ts';
import { useFinanceMonthStore } from '@/stores/financeMonth.ts';

import type { PartialRecord } from '@/core/base.ts';
import {
    type MobileOverviewLayout,
    OverviewWidgetDataRequirement,
    MobileOverviewWidgetNavigationType
} from '@/core/overview_layout.ts';
import { MOBILE_OVERVIEW_WIDGET_DEFINITIONS, DEFAULT_MOBILE_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';

import {
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewUnreconciledTransactionAccountIds,
    getOverviewRecentTransactionsQueries,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    parseMobileOverviewLayout
} from '@/lib/overview_layout.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';
import { getShareCacheImageBlob } from '@/lib/cache.ts';
import logger from '@/lib/logger.ts';

type MainTabBarType = InstanceType<typeof MainTabBar>;

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt } = useI18n();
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
const financeUpcomingStore = useFinanceUpcomingStore();
const financeMonthStore = useFinanceMonthStore();

const tabBar = useTemplateRef<MainTabBarType>('tabBar');
const loanReminder = useTemplateRef<InstanceType<typeof LoanReminderCard>>('loanReminder');
const maturityNotice = useTemplateRef<InstanceType<typeof InvestmentNoticeCard>>('maturityNotice');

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
const seen = homeShown;
homeShown = true;

const layout = computed<MobileOverviewLayout>(() => {
    try {
        return parseMobileOverviewLayout(settingsStore.appSettings.mobileOverviewPageLayout);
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
        }).catch(error => {
            loading.value = false;

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }
}

function reload(done?: () => void): void {
    const force = !!done;
    const promises: Promise<unknown>[] = reloadOverviewData(force);

    loanReminder.value?.reload();
    maturityNotice.value?.reload();

    // Refetches only when a transaction made the balances stale: without this the account list
    // kept the old values until the page was opened again.
    promises.push(accountsStore.loadAllAccounts({ force: false }));

    Promise.all(promises).then(() => {
        done?.();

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

    // the day strip is not a block: it is always there
    promises.push(financeInsightsStore.loadDailyInsights());

    if (requirements[OverviewWidgetDataRequirement.UpcomingPayments]) {
        promises.push(financeUpcomingStore.loadUpcoming());
    }

    if (requirements[OverviewWidgetDataRequirement.MonthSummary]) {
        promises.push(financeMonthStore.loadMonth());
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

.home-navbar .home-greeting {
    font-size: 18px;
    font-weight: 700;
    line-height: 1.15;
    letter-spacing: -0.01em;
    padding-inline-start: 4px;
    /* A long display name takes a second line, without pushing the "i" and the eye off the screen. */
    max-width: calc(100vw - 148px);
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    overflow-wrap: anywhere;
    white-space: normal;
}
</style>

<style>
/* The day strip comes with the blocks; see styles/mobile/base/_motion.scss. */
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .page:not([data-ebk-entered]):not([data-ebk-slide]) .page-content .home-strip {
        animation: ebk-rise 240ms var(--ebk-enter) var(--ebk-step-delay, 0ms) backwards;
    }
}
</style>
