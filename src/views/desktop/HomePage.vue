<template>
    <main-page-layout no-navbar>
        <template #content>
            <overview-dashboard class="home-dashboard-with-fab" :class="getMoodTintClass(financeInsightsStore.daily?.mood)" :layout="layout" :loading="loadingOverview"
                                fit-viewport :fit-viewport-bottom-offset="FAB_SPACE" @refresh="reload" />
            <div class="home-fab-bar">
                <v-btn class="customize-home-button" color="primary" variant="tonal" size="large" rounded="pill"
                       :prepend-icon="mdiTuneVariant" :aria-label="tt('Customize')" @click="router.push('/overview/edit')">
                    {{ tt('Customize') }}
                </v-btn>
                <v-btn class="add-expense-fab" color="primary" size="x-large" rounded="pill" elevation="6"
                       :prepend-icon="mdiPlus" :aria-label="tt('Add Expense')"
                       @click="addExpense">
                    {{ tt('Add Expense') }}
                </v-btn>
            </div>
            <new-login-banner @error="desktopPageStore.addErrorToast" />
        </template>
    </main-page-layout>

    <onboarding-dialog @done="reload(true)" />
    <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
</template>

<script setup lang="ts">
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';
import OnboardingDialog from './finance/OnboardingDialog.vue';
import EditDialog from './transactions/list/dialogs/EditDialog.vue';

import { ref, computed, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';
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
    parseDesktopOverviewLayout,
    isDailyInsightsOptedOut,
    withDailyInsightsWidgetDesktop
} from '@/lib/overview_layout.ts';
import { getMoodTintClass } from '@/lib/finance/insights.ts';
import logger from '@/lib/logger.ts';

import { mdiPlus, mdiTuneVariant } from '@mdi/js';

type EditDialogType = InstanceType<typeof EditDialog>;

// Room kept under the dashboard for the floating "Add Expense" button (see .home-dashboard-with-fab).
const FAB_SPACE: number = 88;

const router = useRouter();
const { tt, formatPercentToLocalizedNumerals } = useI18n();

const settingsStore = useSettingsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const overviewStore = useOverviewStore();
const financeLimitStatusStore = useFinanceLimitStatusStore();
const financeSafeToSpendStore = useFinanceSafeToSpendStore();
const financeInsightsStore = useFinanceInsightsStore();
const desktopPageStore = useDesktopPageStore();

const editDialog = useTemplateRef<EditDialogType>('editDialog');

const loadingOverview = ref<boolean>(true);

const layout = computed<DesktopOverviewLayout>(() => {
    try {
        return withDailyInsightsWidgetDesktop(parseDesktopOverviewLayout(settingsStore.appSettings.desktopOverviewPageLayout), isDailyInsightsOptedOut('desktop'));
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

function reload(force: boolean): void {
    loadingOverview.value = true;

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

    if (requirements[OverviewWidgetDataRequirement.SafeToSpend]) {
        promises.push(financeSafeToSpendStore.loadSafeToSpend());
    }

    // Always loaded: besides the tip widget, the mood tints the home background.
    promises.push(financeInsightsStore.loadDailyInsights());

    if (requirements[OverviewWidgetDataRequirement.DailyTransactionAmounts]) {
        promises.push(overviewStore.loadTransactionDailyAmounts({
            force: force,
            months: getOverviewCalendarHeatmapMonths(layout.value)
        }));
    }

    Promise.all(promises).then(() => {
        loadingOverview.value = false;
        announceLimitAlerts();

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

        reload(false);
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

<style>
/* Mood of the app: a faint glow at the top of the home, from theme colors only (calm primary, success, warning). */
.home-mood {
    --home-mood-rgb: var(--v-theme-primary);
    background-image: radial-gradient(ellipse 90% 420px at 50% 0, rgba(var(--home-mood-rgb), 0.3), transparent 80%);
    background-repeat: no-repeat;
}

.home-mood--great,
.home-mood--good {
    --home-mood-rgb: var(--v-theme-success);
}

.home-mood--worried {
    --home-mood-rgb: var(--v-theme-warning);
}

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

.home-dashboard-with-fab {
    padding-bottom: 88px;
}

.home-fab-bar {
    position: fixed;
    right: 24px;
    bottom: 24px;
    z-index: 1004;
    display: flex;
    align-items: center;
    gap: 12px;
}

.customize-home-button.v-btn {
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
}

.add-expense-fab.v-btn {
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
}
</style>
