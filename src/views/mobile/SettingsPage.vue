<template>
    <!-- The Menu: every destination of the computer menu and every setting (ADR-0022). -->
    <f7-page class="menu-page" @page:afterin="loadStatus">
        <f7-navbar>
            <f7-nav-left class="destination-title">
                {{ tt('Menu') }}
                <screen-help path="/settings" />
            </f7-nav-left>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-list strong inset dividers class="menu-list margin-top">
            <f7-list-item :title="tt('Banks and cards')" :footer="tt('Balances and net worth')" link="/account/list">
                <template #media><menu-badge icon="wallet" /></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Planning') }}</f7-block-title>
        <f7-list strong inset dividers class="menu-list">
            <f7-list-item :title="tt('Bills and statements')" :footer="tt('Bills and who owes me')" link="/finance/bills">
                <template #media><menu-badge icon="receiptText" tone="primary" /></template>
                <template #after><span class="menu-status" v-if="billsStatus">{{ billsStatus }}</span></template>
            </f7-list-item>
            <f7-list-item :title="tt('Spending limits')" :footer="tt('Spending cap per category')" link="/finance/limits">
                <template #media><menu-badge icon="speedometer" tone="primary" /></template>
                <template #after><span class="menu-status" v-if="limitsStatus">{{ limitsStatus }}</span></template>
            </f7-list-item>
            <f7-list-item :title="tt('navSave')" :footer="tt('Goals and savings boxes')" link="/finance/goals">
                <template #media><menu-badge icon="piggyBank" tone="primary" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Investments')" :footer="tt('What you noted and how much it is worth')" link="/finance/investments">
                <template #media><menu-badge icon="trendingUp" tone="primary" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Achievements')" :footer="tt('What you paid off and saved')" link="/finance/achievements">
                <template #media><menu-badge icon="checkDecagram" tone="primary" /></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Analysis') }}</f7-block-title>
        <f7-list strong inset dividers class="menu-list">
            <f7-list-item :title="tt('Reports')" :footer="tt('Summary, projection and charts')" link="/finance/reports">
                <template #media><menu-badge icon="chartBox" tone="primary" /></template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Settings') }}</f7-block-title>
        <f7-list strong inset dividers class="menu-list" data-tour="settings-menu">
            <f7-list-item :title="tt('Organize')" :footer="tt('Categories, tags, templates and scheduled')" link="/settings/organize">
                <template #media><menu-badge icon="shapeOutline" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('Application')" :footer="tt('Theme, preferences, exchange rates, about')" link="/settings/app">
                <template #media><menu-badge icon="cellphoneCog" /></template>
            </f7-list-item>
            <f7-list-item :title="tt('You')" :footer="tt('Profile, security and data')" link="/settings/account">
                <template #media><menu-badge icon="accountCircleOutline" /></template>
            </f7-list-item>
        </f7-list>

        <div class="menu-squares">
            <f7-link class="menu-square ebk-press" href="#" @click="tourStore.start('all')">
                <menu-icon name="mapMarkerPath" />
                <span>{{ tt('tour.restartAll') }}</span>
            </f7-link>
            <f7-link class="menu-square ebk-press" href="#" :class="{ 'disabled': logouting }" @click="logout">
                <menu-icon name="logout" />
                <span>{{ tt('Log Out') }}</span>
            </f7-link>
        </div>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MenuBadge from '@/components/mobile/MenuBadge.vue';
import MenuIcon from '@/components/mobile/MenuIcon.vue';

import { ref, computed } from 'vue';
import type { Router } from 'framework7/types';

import { useMobileFinancePage } from './finance/financePageHelpers.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, showLoading, hideLoading } from '@/lib/ui/mobile.ts';

import { useRootStore } from '@/stores/index.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useTourStore } from '@/stores/tour.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import services from '@/lib/services.ts';
import { buildCalendarItems, summarizeBills } from '@/lib/bills_calendar.ts';
import { setExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt, initLocale } = useI18n();
const { showToast, showConfirm } = useI18nUIComponents();
const { year, month, currencyOf } = useMobileFinancePage();

const rootStore = useRootStore();
const settingsStore = useSettingsStore();
const userStore = useUserStore();
const tourStore = useTourStore();
const limitStatusStore = useFinanceLimitStatusStore();

const logouting = ref<boolean>(false);
// Stays zero while loading or after a failure: the row then shows no status.
const overdueBills = ref<number>(0);

const billsStatus = computed<string>(() => {
    const count = overdueBills.value;
    return count ? tt(count === 1 ? 'format.misc.menuBillsOverdueOne' : 'format.misc.menuBillsOverdue', { count }) : '';
});

const limitsStatus = computed<string>(() => {
    if (!limitStatusStore.loaded || limitStatusStore.loadFailed) {
        return '';
    }

    const count = limitStatusStore.currentMonthItems.filter(item => item.level === 'over').length;
    return count ? tt(count === 1 ? 'format.misc.menuLimitsOverOne' : 'format.misc.menuLimitsOver', { count }) : '';
});

function loadStatus(): void {
    const requested = { year: year.value, month: month.value };

    // the store keeps the failure, the row then shows no status
    limitStatusStore.loadCurrentMonthStatus().catch(() => {});

    Promise.all([
        services.getFinanceCards(requested),
        services.getRecurringBillOccurrences(requested),
        services.getAllInstallmentPlans()
    ]).then(([cardsResponse, occurrencesResponse, plansResponse]) => {
        const items = buildCalendarItems(occurrencesResponse.data?.result ?? [], cardsResponse.data?.result ?? [],
            plansResponse.data?.result ?? [], accountId => currencyOf(accountId));
        overdueBills.value = summarizeBills(items, requested.year, requested.month, undefined, true).overdueCount;
    }).catch(() => {
        overdueBills.value = 0;
    });
}

function logout(): void {
    showConfirm('Are you sure you want to log out?', () => {
        logouting.value = true;
        showLoading(() => logouting.value);

        rootStore.logout().then(() => {
            settingsStore.clearAppSettings();

            initLocale(userStore.currentUserLanguage, settingsStore.appSettings.timeZone).then(localeDefaultSettings => {
                settingsStore.updateLocalizedDefaultSettings(localeDefaultSettings);
            }).finally(() => {
                logouting.value = false;
                hideLoading();

                setExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor);
                props.f7router.navigate('/');
            });
        }).catch(error => {
            logouting.value = false;
            hideLoading();

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    });
}
</script>

<style>
/* The groups sit close, so most of the Menu shows without scrolling. */
.menu-page .menu-list {
    margin-block: 8px 0;
}

.menu-page .block-title {
    margin-block: 16px 0;
}

.menu-squares {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
    margin: 12px calc(16px + var(--f7-safe-area-right)) 0 calc(16px + var(--f7-safe-area-left));
}

.menu-squares .menu-square {
    display: flex;
    justify-content: center;
    gap: 8px;
    min-height: 56px;
    padding: 0 8px;
    border-radius: 24px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
    font-weight: 600;
    text-align: center;
}
</style>
