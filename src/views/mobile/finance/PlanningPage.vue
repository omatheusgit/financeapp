<template>
    <f7-page class="planning-page" ptr @ptr:refresh="reload" @page:afterin="reload()">
        <f7-navbar>
            <f7-nav-left class="destination-title">{{ tt('Plan') }}</f7-nav-left>
        </f7-navbar>

        <template #fixed>
            <main-tab-bar active="plan" />
        </template>

        <div class="planning-card" :key="card.key" v-for="card in cards">
            <f7-link class="planning-card-main ebk-press" :href="card.link">
                <span class="planning-card-badge ebk-tone-badge ebk-tone--primary">
                    <f7-icon :f7="card.icon" aria-hidden="true"></f7-icon>
                </span>
                <span class="planning-card-text">
                    <span class="planning-card-title">{{ tt(card.title) }}</span>
                    <span class="planning-card-status" :class="card.statusClass" v-if="card.status">{{ card.status }}</span>
                </span>
                <f7-icon class="planning-card-chevron" f7="chevron_right" aria-hidden="true"></f7-icon>
            </f7-link>
            <div class="planning-card-progress" v-if="card.progress !== undefined">
                <f7-progressbar :progress="card.progress"></f7-progressbar>
            </div>
            <div class="planning-card-shortcuts">
                <f7-link class="planning-card-shortcut ebk-press" :key="shortcut.path" :href="shortcut.path" v-for="shortcut in card.shortcuts">
                    {{ tt(shortcut.title) }}
                </f7-link>
            </div>
        </div>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import { ref, computed } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useFinanceLimitStatusStore } from '@/stores/financeLimitStatus.ts';

import type { GoalResponse } from '@/models/finance_goal.ts';

import services from '@/lib/services.ts';
import { BILLS_SECTION, GOALS_SECTION, LIMITS_SECTION, getMobileTabs, type MenuSectionTab } from '@/lib/menu_sections.ts';
import { buildCalendarItems, summarizeBills, type BillsSummary } from '@/lib/bills_calendar.ts';

interface PlanningCard {
    key: string;
    title: string;
    icon: string;
    link: string;
    status: string;
    statusClass: string;
    progress?: number;
    shortcuts: MenuSectionTab[];
}

const { getAllLongMonthNames } = useI18n();
const { tt, year, month, formatCents, currencyOf } = useMobileFinancePage();

const limitStatusStore = useFinanceLimitStatusStore();

// Each status stays undefined while loading or after a failure: the card then shows only its name.
const bills = ref<BillsSummary | undefined>(undefined);
const goals = ref<GoalResponse[] | undefined>(undefined);

const monthName = computed<string>(() => (getAllLongMonthNames()[month.value - 1] ?? '').toLocaleLowerCase());

const billsStatus = computed<{ status: string, statusClass: string }>(() => {
    const summary = bills.value;

    if (!summary) {
        return { status: '', statusClass: '' };
    }

    if (!summary.openCount) {
        return { status: tt('format.misc.planningBillsAllPaid', { month: monthName.value }), statusClass: '' };
    }

    const amount = Object.entries(summary.toPayByCurrency).map(([currency, total]) => formatCents(total, currency)).join(' + ');
    const toPay = tt('format.misc.planningBillsToPay', { amount });

    if (!summary.overdueCount) {
        return { status: toPay, statusClass: '' };
    }

    return { status: `${toPay}, ${tt('format.misc.planningBillsOverdue', { count: summary.overdueCount })}`, statusClass: 'finance-text-over' };
});

const limitsStatus = computed<{ status: string, statusClass: string }>(() => {
    if (!limitStatusStore.loaded || limitStatusStore.loadFailed) {
        return { status: '', statusClass: '' };
    }

    const items = limitStatusStore.currentMonthItems;
    const over = items.filter(item => item.level === 'over').length;
    const warning = items.filter(item => item.level === 'warning').length;

    if (over) {
        return { status: tt('format.misc.planningLimitsOver', { count: over, month: monthName.value }), statusClass: 'finance-text-over' };
    } else if (warning) {
        return { status: tt('format.misc.planningLimitsWarning', { count: warning }), statusClass: 'finance-text-warning' };
    }

    return { status: tt(items.length ? 'All within the limits' : 'No limits set'), statusClass: '' };
});

const goalsTotals = computed<{ saved: number, target: number } | undefined>(() => {
    if (!goals.value) {
        return undefined;
    }

    const active = goals.value.filter(goal => goal.status === 'active');

    return {
        saved: active.reduce((sum, goal) => sum + (goal.progress?.saved ?? 0), 0),
        target: active.reduce((sum, goal) => sum + goal.targetAmount, 0)
    };
});

const cards = computed<PlanningCard[]>(() => {
    const totals = goalsTotals.value;

    return [{
        key: 'bills',
        title: BILLS_SECTION.title,
        icon: 'doc_text_fill',
        link: '/finance/bills',
        ...billsStatus.value,
        shortcuts: BILLS_SECTION.tabs.slice(1)
    }, {
        key: 'limits',
        title: LIMITS_SECTION.title,
        icon: 'gauge',
        link: '/finance/limits',
        ...limitsStatus.value,
        shortcuts: LIMITS_SECTION.tabs.slice(1)
    }, {
        key: 'goals',
        title: GOALS_SECTION.title,
        icon: 'flag_fill',
        link: '/finance/goals',
        status: !totals ? '' : (totals.target ? tt('format.misc.planningGoalsSaved', { saved: formatCents(totals.saved), target: formatCents(totals.target) }) : tt('No goals yet')),
        statusClass: '',
        progress: totals?.target ? Math.min(100, Math.floor(totals.saved * 100 / totals.target)) : undefined,
        shortcuts: getMobileTabs(GOALS_SECTION).slice(1)
    }];
});

function reload(done?: () => void): void {
    const requested = { year: year.value, month: month.value };

    Promise.allSettled([
        limitStatusStore.loadCurrentMonthStatus(),
        services.getAllGoals().then(response => {
            goals.value = response.data?.result ?? [];
        }),
        Promise.all([
            services.getFinanceCards(requested),
            services.getRecurringBillOccurrences(requested),
            services.getAllInstallmentPlans()
        ]).then(([cardsResponse, occurrencesResponse, plansResponse]) => {
            const items = buildCalendarItems(occurrencesResponse.data?.result ?? [], cardsResponse.data?.result ?? [],
                plansResponse.data?.result ?? [], accountId => currencyOf(accountId));
            bills.value = summarizeBills(items, requested.year, requested.month, undefined, true);
        })
    ]).then(() => {
        done?.();
    });
}

reload();
</script>

<style>
.planning-card {
    margin: 12px calc(16px + var(--f7-safe-area-right)) 0 calc(16px + var(--f7-safe-area-left));
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color);
}

.planning-card .planning-card-main {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 44px;
    color: var(--f7-text-color);
}

.planning-card-badge {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    border-radius: 12px;
}

.planning-card-badge i {
    font-size: 22px;
}

.planning-card-text {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-width: 0;
}

.planning-card-title {
    font-size: 17px;
    font-weight: 700;
}

.planning-card-status {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.planning-card-status.finance-text-over,
.planning-card-status.finance-text-warning {
    font-weight: 600;
}

.planning-card-status.finance-text-over {
    color: var(--f7-color-red);
}

.planning-card-status.finance-text-warning {
    color: #8a5a00;
}

.dark .planning-card-status.finance-text-warning {
    color: #f2b134;
}

.planning-card .planning-card-chevron {
    font-size: 18px;
    opacity: 0.4;
}

.planning-card-progress {
    margin-top: 12px;
}

.planning-card-shortcuts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 12px;
}

.planning-card .planning-card-shortcut {
    min-height: 36px;
    padding: 0 14px;
    border-radius: 999px;
    background: var(--f7-page-bg-color);
    color: var(--f7-text-color);
    font-size: 14px;
    font-weight: 600;
}

/*
 * The three cards are what this screen has to show: they rise one after the other even when the bottom bar
 * brings it, in place of the slide (styles/mobile/base/_motion.scss). Coming back from a card shows it as it was.
 */
@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .planning-page[data-ebk-slide]:not([data-ebk-entered]) .page-content > .planning-card {
        animation: ebk-rise 240ms var(--ebk-enter) var(--ebk-step-delay, 0ms) backwards;
    }
}
</style>
