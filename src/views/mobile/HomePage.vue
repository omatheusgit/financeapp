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

        <f7-toolbar tabbar icons bottom class="main-tabbar">
            <f7-link class="link tab-link-active" href="/" :aria-label="tt('Home')" aria-current="page">
                <f7-icon f7="house_fill" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Home') }}</span>
            </f7-link>
            <f7-link class="link" href="/transaction/list" :aria-label="tt('Movements')">
                <f7-icon f7="square_list" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Movements') }}</span>
            </f7-link>
            <!-- "homepage-add-button" must have the "dragenabled" class, otherwise the popover disappears immediately after the second long press -->
            <f7-link id="homepage-add-button" class="link dragenabled main-tabbar-add"
                     href="/transaction/add"
                     :aria-label="tt('Add Transaction')"
                     @taphold="openTransactionTemplatePopover">
                <span class="main-tabbar-add-circle">
                    <f7-icon f7="plus" aria-hidden="true"></f7-icon>
                </span>
            </f7-link>
            <f7-link class="link" href="/finance" :aria-label="tt('Plan')">
                <f7-icon f7="square_grid_2x2" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('Plan') }}</span>
            </f7-link>
            <f7-link class="link" href="/settings" :aria-label="tt('More')">
                <f7-icon f7="ellipsis_circle" aria-hidden="true"></f7-icon>
                <span class="tabbar-label">{{ tt('More') }}</span>
            </f7-link>
        </f7-toolbar>

        <f7-popover class="template-popover-menu" target-el="#homepage-add-button"
                    v-model:opened="showTransactionTemplatePopover">
            <f7-list dividers v-if="hasTransactionAddMenuItems">
                <f7-list-item key="AIClipboardTextRecognition" link="#" no-chevron popover-close
                              :title="tt('AI Clipboard Text Recognition')"
                              @click="addByRecognizingClipboardText"
                              v-if="isTransactionFromAITextRecognitionEnabled()">
                    <template #media>
                        <f7-icon f7="wand_stars"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item key="AIImageRecognition" link="#" no-chevron popover-close
                              :title="tt('AI Image Recognition')"
                              @click="showAIReceiptImageRecognitionSheet = true"
                              v-if="isTransactionFromAIImageRecognitionEnabled()">
                    <template #media>
                        <f7-icon f7="wand_stars"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item popover-close :key="template.id" :title="template.name"
                              :link="'/transaction/add?templateId=' + template.id"
                              v-for="template in allNormalTransactionTemplates">
                    <template #media>
                        <f7-icon f7="doc_plaintext"></f7-icon>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <a-i-image-recognition-sheet ref="aiImageRecognitionSheet"
                                     v-model:show="showAIReceiptImageRecognitionSheet"
                                     @recognition:change="onReceiptRecognitionChanged"/>
    </f7-page>
</template>

<script setup lang="ts">
import NewLoginBanner from '@/components/common/NewLoginBanner.vue';
import AIImageRecognitionSheet, { type AIImageRecognitionResult } from '@/components/mobile/AIImageRecognitionSheet.vue';
import InstallPromptCard from '@/components/mobile/InstallPromptCard.vue';
import OverviewDashboard from './overview/OverviewDashboard.vue';
import OnboardingPopup from './finance/OnboardingPopup.vue';

import { ref, computed, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';
import { f7ready } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, isiOS } from '@/lib/ui/mobile.ts';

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

import { TransactionTemplate } from '@/models/transaction_template.ts';

import { isFunction } from '@/lib/common.ts';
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
import {
    isTransactionFromAITextRecognitionEnabled,
    isTransactionFromAIImageRecognitionEnabled
} from '@/lib/server_settings.ts';
import logger from '@/lib/logger.ts';

type AIImageRecognitionSheetType = InstanceType<typeof AIImageRecognitionSheet>;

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

const aiImageRecognitionSheet = useTemplateRef<AIImageRecognitionSheetType>('aiImageRecognitionSheet');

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
const showTransactionTemplatePopover = ref<boolean>(false);
const showAIReceiptImageRecognitionSheet = ref<boolean>(false);

const allNormalTransactionTemplates = computed<TransactionTemplate[]>(() => transactionTemplatesStore.allVisibleNormalTemplates);

const layout = computed<MobileOverviewLayout>(() => {
    try {
        return withDailyInsightsWidgetMobile(parseMobileOverviewLayout(settingsStore.appSettings.mobileOverviewPageLayout), isDailyInsightsOptedOut('mobile'));
    } catch (error) {
        logger.warn('failed to parse mobile overview page layout, fallback to default layout', error);
        return DEFAULT_MOBILE_OVERVIEW_LAYOUT;
    }
});

const hasTransactionAddMenuItems = computed<boolean>(() => isTransactionFromAITextRecognitionEnabled() || isTransactionFromAIImageRecognitionEnabled() || (allNormalTransactionTemplates.value && allNormalTransactionTemplates.value.length > 0));

function openTransactionTemplatePopover(): void {
    if (hasTransactionAddMenuItems.value) {
        showTransactionTemplatePopover.value = true;
    }
}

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
                aiImageRecognitionSheet.value?.loadImage(responses[0]);
                showAIReceiptImageRecognitionSheet.value = true;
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

function addByRecognizingClipboardText(): void {
    if (navigator.clipboard && isFunction(navigator.clipboard.readText) && !isiOS()) {
        navigator.clipboard.readText().then(text => {
            const clipboardText = text && text.trim() ? text.trim() : '';
            props.f7router.navigate('/transaction/add', {
                props: {
                    autoRecognizeClipboardText: clipboardText,
                }
            });
        }).catch(error => {
            logger.error('failed to read clipboard', error);
            props.f7router.navigate('/transaction/add', {
                props: {
                    autoRecognizeClipboardText: '',
                }
            });
        });
    } else {
        props.f7router.navigate('/transaction/add', {
            props: {
                autoRecognizeClipboardText: '',
            }
        });
    }
}

function onReceiptRecognitionChanged(result: AIImageRecognitionResult): void {
    const recognizedResponse = result.response;
    const autoUploadRecognizedImage = settingsStore.appSettings.autoUploadTransactionPictureForAIRecognition;
    const params: string[] = [];

    if (recognizedResponse.type) {
        params.push(`type=${recognizedResponse.type}`);
    }

    if (recognizedResponse.time) {
        params.push(`time=${recognizedResponse.time}`);
    }

    if (recognizedResponse.categoryId) {
        params.push(`categoryId=${recognizedResponse.categoryId}`);
    }

    if (recognizedResponse.sourceAccountId) {
        params.push(`accountId=${recognizedResponse.sourceAccountId}`);
    }

    if (recognizedResponse.destinationAccountId) {
        params.push(`destinationAccountId=${recognizedResponse.destinationAccountId}`);
    }

    if (recognizedResponse.sourceAmount) {
        params.push(`amount=${recognizedResponse.sourceAmount}`);
    }

    if (recognizedResponse.destinationAmount) {
        params.push(`destinationAmount=${recognizedResponse.destinationAmount}`);
    }

    if (recognizedResponse.tagIds) {
        params.push(`tagIds=${recognizedResponse.tagIds.join(',')}`);
    }

    if (recognizedResponse.comment) {
        params.push(`comment=${encodeURIComponent(recognizedResponse.comment)}`);
    }

    params.push(`noTransactionDraft=true`);

    props.f7router.navigate(`/transaction/add?${params.join('&')}`, {
        props: {
            autoUploadPicture: autoUploadRecognizedImage ? result.imageFile : undefined,
        }
    });
}

function onNavigate(type: MobileOverviewWidgetNavigationType, path?: string): void {
    if (type === MobileOverviewWidgetNavigationType.Url && path) {
        props.f7router.navigate(path);
    } else if (type === MobileOverviewWidgetNavigationType.AIClipboardTextRecognition) {
        addByRecognizingClipboardText();
    } else if (type === MobileOverviewWidgetNavigationType.AIImageRecognition) {
        showAIReceiptImageRecognitionSheet.value = true;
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

.tabbar.main-tabbar .link i + span.tabbar-label {
    margin-top: 2px;
}

.toolbar.main-tabbar,
.toolbar.main-tabbar .toolbar-inner {
    overflow: visible;
}

.toolbar.main-tabbar .link {
    color: var(--f7-tabbar-link-inactive-color, #8e8e93);
    min-width: 0;
}

.toolbar.main-tabbar .link {
    flex: 1 1 0;
    padding-inline: 0;
    overflow: visible;
}

.toolbar.main-tabbar .link.main-tabbar-add {
    flex: 0 0 64px;
    overflow: visible;
}

.toolbar.main-tabbar .link .tabbar-label {
    font-size: 10px;
    letter-spacing: -0.01em;
    font-weight: 500;
    white-space: nowrap;
}

.toolbar.main-tabbar .link.tab-link-active {
    color: var(--f7-theme-color);
}

.toolbar.main-tabbar .link.tab-link-active .tabbar-label {
    font-weight: 700;
}

.toolbar.main-tabbar .link.main-tabbar-add {
    color: #fff;
}

.main-tabbar-add-circle {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 52px;
    height: 52px;
    margin-top: -16px;
    border-radius: 50%;
    background-color: var(--f7-theme-color);
    color: #fff;
    box-shadow: 0 6px 16px rgba(11, 122, 143, 0.35);
}

.dark .main-tabbar-add-circle {
    color: #06323b;
}

.main-tabbar-add-circle i {
    font-size: 28px;
    width: 28px;
    height: 28px;
    line-height: 28px;
}

.template-popover-menu .popover-inner {
    max-height: 400px;
    overflow-y: auto;
}
</style>
