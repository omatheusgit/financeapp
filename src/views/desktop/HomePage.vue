<template>
    <main-page-layout no-navbar>
        <template #content>
            <new-login-banner in-flow @error="desktopPageStore.addErrorToast" />
            <daily-strip class="home-strip" @add-expense="addExpense" />
            <loan-reminder-card ref="loanReminder" @received="reload(false)" @resize="reminderHeight = $event" />
            <investment-notice-card ref="maturityNotice" @resize="noticeHeight = $event" />
            <overview-dashboard :layout="layout" :loading="loadingOverview" :reserved-height="reminderHeight + noticeHeight"
                                @refresh="reload($event)" />
        </template>
    </main-page-layout>

    <onboarding-dialog @done="reload(true)" />
    <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
</template>

<script setup lang="ts">
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';
import DailyStrip from './overview/DailyStrip.vue';
import OnboardingDialog from './finance/OnboardingDialog.vue';
import EditDialog from './transactions/list/dialogs/EditDialog.vue';
import LoanReminderCard from './finance/loans/LoanReminderCard.vue';
import InvestmentNoticeCard from './finance/investments/InvestmentNoticeCard.vue';

import { ref, computed, useTemplateRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';
import { useFinanceUpcomingStore } from '@/stores/financeUpcoming.ts';
import { useFinanceMonthStore } from '@/stores/financeMonth.ts';
import { useFinanceCompanyStore } from '@/stores/financeCompany.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import type { PartialRecord } from '@/core/base.ts';
import { TransactionType } from '@/core/transaction.ts';
import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';
import { type DesktopOverviewLayout, OverviewWidgetDataRequirement } from '@/core/overview_layout.ts';
import { DESKTOP_OVERVIEW_WIDGET_DEFINITIONS, DEFAULT_DESKTOP_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';

import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';
import { getShareCacheImageBlob } from '@/lib/cache.ts';
import {
    getOverviewDataRequirements,
    getOverviewTransactionOverviewMonths,
    getOverviewUnreconciledTransactionAccountIds,
    getOverviewRecentTransactionsQueries,
    getOverviewAssetTrendMonths,
    getOverviewCalendarHeatmapMonths,
    getOverviewTransactionCategoryStatisticDateTypes,
    parseDesktopOverviewLayout
} from '@/lib/overview_layout.ts';
import logger from '@/lib/logger.ts';

type EditDialogType = InstanceType<typeof EditDialog>;

const { formatPercentToLocalizedNumerals } = useI18n();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const overviewStore = useOverviewStore();
const financeLimitStatusStore = useFinanceLimitStatusStore();
const financeSafeToSpendStore = useFinanceSafeToSpendStore();
const financeUpcomingStore = useFinanceUpcomingStore();
const financeMonthStore = useFinanceMonthStore();
const financeCompanyStore = useFinanceCompanyStore();
const financeInsightsStore = useFinanceInsightsStore();
const desktopPageStore = useDesktopPageStore();

const editDialog = useTemplateRef<EditDialogType>('editDialog');

const loadingOverview = ref<boolean>(true);

const loanReminder = useTemplateRef<InstanceType<typeof LoanReminderCard>>('loanReminder');
const reminderHeight = ref<number>(0);
const maturityNotice = useTemplateRef<InstanceType<typeof InvestmentNoticeCard>>('maturityNotice');
const noticeHeight = ref<number>(0);

const layout = computed<DesktopOverviewLayout>(() => {
    try {
        return parseDesktopOverviewLayout(settingsStore.appSettings.desktopOverviewPageLayout);
    } catch (error) {
        logger.warn('failed to parse desktop overview page layout, fallback to default layout', error);
        return DEFAULT_DESKTOP_OVERVIEW_LAYOUT;
    }
});

function clearShareImageCache(): void {
    getShareCacheImageBlob().then(blob => {
        if (blob) {
            logger.warn('desktop version does not support receving shared image, the share image cache has been cleared');
        }
    });
}

// One toast per category and level, once per month: a limit that crossed 80% or 100%.
function announceLimitAlerts(): void {
    for (const alert of financeLimitStatusStore.consumeNewAlerts().slice(0, 3)) {
        const category = transactionCategoriesStore.allTransactionCategoriesMap[alert.categoryId];

        desktopPageStore.addToast(alert.level === 'exceeded' ? 'format.misc.limitAlertExceeded' : 'format.misc.limitAlertWarning', {
            category: category?.name ?? '',
            percent: formatPercentToLocalizedNumerals(alert.percent, 0, '<1')
        });
    }
}

function reload(force: boolean, announce?: boolean): void {
    loadingOverview.value = true;
    // not in the list below: it loads on its own when mounted and a failure only hides it
    loanReminder.value?.reload();
    maturityNotice.value?.reload();

    const requirements: PartialRecord<OverviewWidgetDataRequirement, boolean> = getOverviewDataRequirements(layout.value, DESKTOP_OVERVIEW_WIDGET_DEFINITIONS);
    const promises: Promise<unknown>[] = [
        accountsStore.loadAllAccounts({ force: false }),
        transactionCategoriesStore.loadAllCategories({ force: false })
    ];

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

    if (requirements[OverviewWidgetDataRequirement.MonthSummary]) {
        promises.push(financeMonthStore.loadMonth());
    }

    if (requirements[OverviewWidgetDataRequirement.UpcomingPayments]) {
        promises.push(financeUpcomingStore.loadUpcoming());
    }

    if (requirements[OverviewWidgetDataRequirement.SafeToSpend]) {
        promises.push(financeSafeToSpendStore.loadSafeToSpend());
        promises.push(financeCompanyStore.loadCompanyAccounts());
    }

    promises.push(financeInsightsStore.loadDailyInsights());

    if (requirements[OverviewWidgetDataRequirement.DailyTransactionAmounts]) {
        promises.push(overviewStore.loadTransactionDailyAmounts({
            force: force,
            months: getOverviewCalendarHeatmapMonths(layout.value)
        }));
    }

    Promise.all(promises).then(() => {
        loadingOverview.value = false;

        if (announce) {
            announceLimitAlerts();
        } else {
            // opening the home says nothing: the limits block already shows what is over
            financeLimitStatusStore.consumeNewAlerts();
        }

        if (force) {
            desktopPageStore.addToast('Data has been updated');
        }
    }).catch(error => {
        loadingOverview.value = false;

        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

function addExpense(): void {
    editDialog.value?.open({
        type: TransactionType.Expense
    }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        reload(false, true);
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}

clearShareImageCache();

if (isUserLogined() && isUserUnlocked()) {
    reload(false);
}
</script>

<style lang="scss">
.overview-card-background {
    position: absolute;
    inline-size: 9rem;
    inset-block-end: 0;
    inset-inline-end: 0;
}

.overview-card-background-image {
    position: absolute;
    inline-size: 5rem;
    inset-block-end: 0.5rem;
    inset-inline-end: 1rem;
}

</style>
