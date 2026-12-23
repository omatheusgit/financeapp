<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Reports')"></f7-nav-title>
        </f7-navbar>

        <section-tabs current="/finance/reports" />

        <template #fixed>
            <main-tab-bar active="more" />
        </template>

        <f7-block-title>{{ tt('Compare days') }}</f7-block-title>
        <f7-block class="margin-vertical-half">
            <div class="reports-weekday-picker">
                <f7-button small round :fill="weekday === item.type" :outline="weekday !== item.type"
                           :key="item.type" v-for="item in weekdayOptions"
                           @click="weekday = item.type">{{ item.displayName.substring(0, 3) }}</f7-button>
            </div>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="#" :title="tt('Period')" :after="weekCountName" @click="showWeekCountPopup = true">
                <list-item-selection-popup value-type="item" key-field="type" value-field="type"
                                           title-field="displayName" :title="tt('Period')"
                                           :items="weekCountOptions"
                                           v-model:show="showWeekCountPopup"
                                           v-model="weekCount">
                </list-item-selection-popup>
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title"
                          :header="tt('format.misc.averageSpendingOnWeekday', { weekday: weekdayName })"
                          :title="formatAmount(weekdayComparison.averageExpense)" />
            <f7-list-item class="list-item-with-header-and-title"
                          :header="tt('format.misc.latestWeekdayVsAverage', { weekday: weekdayName })">
                <template #title>
                    <span :class="changeClass(weekdayComparison.latestVsAverageExpensePercent)">{{ formatChange(weekdayComparison.latestVsAverageExpensePercent) }}</span>
                </template>
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title"
                          :header="tt('format.misc.weekdaysWithoutSpending', { weekday: weekdayName })"
                          :title="`${weekdayComparison.daysWithoutExpense} / ${weekdayComparison.days.length}`" />
        </f7-list>

        <f7-block strong inset class="margin-vertical-half" :class="{ 'skeleton-text': loading }">
            <div class="reports-bar-row" :key="day.date" v-for="day in reversedWeekdayDays">
                <span class="reports-bar-label">{{ formatDate(day.date) }}</span>
                <div class="reports-bar-track">
                    <div class="reports-bar" :style="{ width: barWidth(day.expense) + '%', backgroundColor: amountColors.expenseAmountColor }"></div>
                </div>
                <span class="reports-bar-value" :class="{ 'text-bold': day.date === weekdayComparison.highestExpenseDate }">{{ formatAmount(day.expense) }}</span>
            </div>
        </f7-block>

        <f7-block-title>{{ tt('Day against day') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-input type="date" :label="tt('First day')" :min="minDate" :max="today"
                           :value="firstDate" @input="firstDate = $event.target.value" />
            <f7-list-item :title="tt('Outflows')" :after="firstDayTotals ? formatAmount(firstDayTotals.expense) : '-'" />
            <f7-list-input type="date" :label="tt('Second day')" :min="minDate" :max="today"
                           :value="secondDate" @input="secondDate = $event.target.value" />
            <f7-list-item :title="tt('Outflows')" :after="secondDayTotals ? formatAmount(secondDayTotals.expense) : '-'" />
        </f7-list>
        <f7-block class="margin-vertical-half" v-if="dayAgainstDayText">{{ dayAgainstDayText }}</f7-block>
        <f7-block class="margin-vertical-half text-color-orange" v-if="hasDateOutsideHistory">{{ tt('Pick dates from the last 13 months.') }}</f7-block>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': categoryRowsLoading }"
                 v-if="firstDayTotals && secondDayTotals">
            <f7-list-item group-title :title="tt('By category')" />
            <f7-list-item :title="tt('No spending on these days')" v-if="!categoryRows.length && !categoryRowsLoading" />
            <f7-list-item :key="row.categoryId" :title="getCategory(row.categoryId)?.name ?? '-'" v-for="row in categoryRows">
                <template #media>
                    <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(getCategory(row.categoryId)?.type ?? CategoryType.Expense)}`">
                        <ItemIcon :icon-type="getCategoryIconType(getCategory(row.categoryId)?.iconType)"
                                  :icon-id="getCategory(row.categoryId)?.icon ?? ''" :color="getCategory(row.categoryId)?.color" />
                    </span>
                </template>
                <template #after>
                    <div class="text-align-right">
                        <div>{{ formatAmount(row.first) }} · {{ formatAmount(row.second) }}</div>
                        <small :class="{ 'text-color-red': row.difference.isPositive(), 'text-color-green': row.difference.isNegative() }">
                            {{ row.difference.isPositive() ? '+' : '' }}{{ formatAmount(row.difference) }}
                        </small>
                    </div>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Month by month') }}</f7-block-title>
        <f7-block class="margin-vertical-half">
            <f7-button small outline :disabled="loading || !monthlyTotals.length" :text="tt('Export CSV')" @click="exportMonthlyCsv"></f7-button>
        </f7-block>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading }">
            <f7-list-item class="list-item-with-header-and-title" :key="month.month" v-for="month in reversedMonthlyTotals"
                          :header="formatMonth(month.month)">
                <template #title>
                    <span :class="{ 'text-color-red': month.net.isNegative() }">{{ tt('Left over') }}: {{ formatAmount(month.net) }}</span>
                </template>
                <template #footer>
                    <span :style="{ color: amountColors.incomeAmountColor }">{{ tt('Inflows') }} {{ formatAmount(month.income) }}</span>
                    <span> · </span>
                    <span :style="{ color: amountColors.expenseAmountColor }">{{ tt('Outflows') }} {{ formatAmount(month.expense) }}</span>
                </template>
                <template #after>
                    <span :class="changeClass(month.expenseChangePercent)">{{ formatChange(month.expenseChangePercent) }}</span>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-block-title>{{ tt('Flow') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item link="#" :title="tt('Month')" :after="flowMonthName" @click="showFlowMonthPopup = true">
                <list-item-selection-popup value-type="item" key-field="value" value-field="value"
                                           title-field="title" :title="tt('Month')"
                                           :items="flowMonthOptions"
                                           v-model:show="showFlowMonthPopup"
                                           v-model="flowMonth">
                </list-item-selection-popup>
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" :header="tt('Inflows')">
                <template #title><span :style="{ color: amountColors.incomeAmountColor }">{{ formatCentavos(flow.incomeTotal) }}</span></template>
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" :header="tt('Outflows')">
                <template #title><span :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(flow.expenseTotal) }}</span></template>
            </f7-list-item>
        </f7-list>
        <!-- a Sankey is unreadable on a phone: the same flow is shown as categories ranked by spending -->
        <div class="reports-flow-nav">
            <f7-link icon-only icon-f7="chevron_left" :aria-label="tt('Previous month')"
                     :class="{ disabled: flowLoading || !canShiftFlowBack }" @click="moveFlowMonth(-1)"></f7-link>
            <span class="reports-flow-nav-month" aria-live="polite">{{ flowMonthName }}</span>
            <f7-link icon-only icon-f7="chevron_right" :aria-label="tt('Next month')"
                     :class="{ disabled: flowLoading || !canShiftFlowForward }" @click="moveFlowMonth(1)"></f7-link>
        </div>
        <f7-block strong inset class="margin-vertical-half reports-flow-list reports-swipe-area"
                  :class="{ 'skeleton-text': flowLoading, 'reports-swipe-dragging': flowSwipe.dragging.value }"
                  :style="swipeStyle" v-bind="flowSwipe.handlers">
            <transition :name="`reports-slide-${slideDirection}`" mode="out-in" appear>
                <div :key="flowMonth">
                    <div v-if="flowFailed && !flowLoading">{{ tt('Could not load the flow of this month.') }}</div>
                    <div v-else-if="!flowRanking.length && !flowLoading">{{ tt('No income or spending in this month.') }}</div>
                    <div class="reports-flow-row" :class="{ 'reports-flow-row-static': node.synthetic }"
                         :role="node.synthetic ? undefined : 'button'" :tabindex="node.synthetic ? undefined : 0"
                         :key="node.id" v-for="node in flowRanking"
                         @click="openFlowNode(node)" @keydown.enter.prevent="openFlowNode(node)">
                        <div class="reports-flow-row-head">
                            <span class="reports-flow-row-name">{{ getFlowName(node.id) }}</span>
                            <span class="reports-flow-row-value">{{ formatCentavos(node.cents) }}</span>
                            <small class="reports-flow-row-percent">{{ formatFlowPercent(node.percent) }}</small>
                        </div>
                        <div class="reports-bar-track">
                            <div class="reports-bar" :style="{ width: Math.max(2, node.percent) + '%', backgroundColor: node.synthetic ? 'rgba(127, 127, 127, 0.5)' : amountColors.expenseAmountColor }"></div>
                        </div>
                    </div>
                </div>
            </transition>
        </f7-block>
        <category-drill-sheet-mobile ref="drillSheet" />

        <template v-if="hasBusiness">
            <f7-block-title>{{ tt('Business (last 12 months)') }}</f7-block-title>
            <f7-block strong inset class="margin-vertical-half" v-if="businessFailed">{{ tt('Could not load the business summary.') }}</f7-block>
            <f7-list strong inset dividers class="margin-vertical-half" v-else-if="business">
                <f7-list-item class="list-item-with-header-and-title" :header="tt('Business revenue')">
                    <template #title><span :style="{ color: amountColors.incomeAmountColor }">{{ formatCentavos(business.revenue) }}</span></template>
                </f7-list-item>
                <f7-list-item class="list-item-with-header-and-title" :header="tt('DAS paid')">
                    <template #title><span :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(business.das) }}</span></template>
                </f7-list-item>
                <f7-list-item class="list-item-with-header-and-title" :header="tt('Other business expenses')">
                    <template #title><span :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(business.otherExpense) }}</span></template>
                </f7-list-item>
                <f7-list-item class="list-item-with-header-and-title" :header="tt('Business result')">
                    <template #title><span>{{ formatCentavos(business.result) }}</span></template>
                </f7-list-item>
                <f7-list-item class="list-item-with-header-and-title" :header="tt('Pro-labore received')"
                              :title="formatCentavos(business.proLabore)" v-if="business.proLabore" />
            </f7-list>
            <f7-block class="margin-vertical-half"><small>{{ tt('Counts the entries of the “Empresa” category, in inflows and outflows.') }}</small></f7-block>
        </template>

        <f7-block-title>{{ tt('Cards') }}</f7-block-title>
        <f7-list strong inset dividers class="margin-vertical-half">
            <f7-list-item :title="tt('No credit cards yet')" v-if="!cards.length" />
            <f7-list-item class="list-item-with-header-and-title" :key="card.account.id" v-for="card in cards"
                          :title="card.account.name">
                <template #media>
                    <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`">
                        <ItemIcon :icon-type="getAccountIconType(card.account.iconType)" :icon-id="card.account.icon" :color="card.account.color" />
                    </span>
                </template>
                <template #footer>
                    <div v-if="card.bills && card.bills.open">{{ tt('Bill open') }}: {{ formatCentavos(card.bills.open.amount, card.currency) }} · {{ tt('format.misc.billDueOn', { date: formatUnixDate(card.bills.open.dueUnixTime) }) }}</div>
                    <div v-if="card.bills && card.bills.lastClosed">
                        {{ tt('Last bill') }}: {{ formatCentavos(card.bills.lastClosed.amount, card.currency) }}
                        <span :class="card.bills.lastClosed.overdue ? 'text-color-red' : card.bills.lastClosed.status === 'paid' ? 'text-color-green' : 'text-color-orange'">
                            · {{ getBillStatusName(card.bills.lastClosed.status, card.bills.lastClosed.overdue) }}
                        </span>
                    </div>
                    <div v-if="!card.bills && !cardStatementsFailed">{{ tt('Set closing and due days to see bills') }}</div>
                    <f7-progressbar class="margin-top-half" :progress="Math.min(card.usage.usedPercent ?? 0, 100)"
                                    :style="{ '--f7-progressbar-progress-color': (card.usage.usedPercent ?? 0) >= 80 ? 'var(--f7-color-red)' : '' }" />
                </template>
                <template #after>
                    <div class="text-align-right">
                        <div>{{ formatAmount(card.usage.used, card.currency) }}</div>
                        <small v-if="card.usage.available">{{ tt('Limit') }}: {{ formatAmount(card.limit, card.currency) }}</small>
                    </div>
                </template>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import { CategoryType } from '@/core/category.ts';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import CategoryDrillSheetMobile from '@/components/mobile/CategoryDrillSheetMobile.vue';

import { ref, computed, useTemplateRef } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useReportsPageBase } from '@/views/base/finance/ReportsPageBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';

import type { BigDecimal } from '@/core/numeral.ts';

import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getMonthDeltaOfSwipe } from '@/lib/category_drill.ts';
import { useSwipeCard } from '@/lib/swipe_card.ts';
import type { FlowNode } from '@/lib/finance_flow.ts';
import { getAccountTone, getCategoryTone } from '@/lib/tone.ts';

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const environmentsStore = useEnvironmentsStore();

const {
    loading,
    today,
    minDate,
    weekday,
    weekCount,
    weekCountOptions,
    weekdayOptions,
    weekdayName,
    firstDate,
    secondDate,
    amountColors,
    weekdayComparison,
    firstDayTotals,
    secondDayTotals,
    hasDateOutsideHistory,
    dayAgainstDayText,
    monthlyTotals,
    cards,
    cardStatementsFailed,
    categoryRows,
    categoryRowsLoading,
    flowMonth,
    flowMonthOptions,
    flow,
    flowLoading,
    flowFailed,
    business,
    businessFailed,
    hasBusiness,
    getFlowName,
    getFlowListRoute,
    getFlowDrillRequest,
    shiftFlowMonth,
    canShiftFlowBack,
    canShiftFlowForward,
    getCategory,
    formatAmount,
    formatChange,
    formatDate,
    formatMonth,
    formatUnixDate,
    formatCentavos,
    getBillStatusName,
    exportMonthlyCsv,
    loadData
} = useReportsPageBase(() => environmentsStore.framework7DarkMode || false);

const showWeekCountPopup = ref<boolean>(false);
const showFlowMonthPopup = ref<boolean>(false);

const flowMonthName = computed<string>(() => flowMonthOptions.value.find(item => item.value === flowMonth.value)?.title ?? '');
// the expense categories (and the left over), biggest first; income is already summed in the header
const flowRanking = computed(() => flow.value.targets);

const drillSheet = useTemplateRef<InstanceType<typeof CategoryDrillSheetMobile>>('drillSheet');
const slideDirection = ref<'next' | 'previous'>('next');

function moveFlowMonth(delta: -1 | 1): void {
    slideDirection.value = delta > 0 ? 'next' : 'previous';
    shiftFlowMonth(delta);
}

// a horizontal drag on the list changes the month; a vertical drag still scrolls the page (touch-action: pan-y)
const flowSwipe = useSwipeCard(decision => moveFlowMonth(getMonthDeltaOfSwipe(decision)), { allowOnInteractive: true });
const swipeStyle = computed(() => flowSwipe.dragging.value && flowSwipe.deltaX.value !== 0 ? { transform: `translateX(${Math.round(flowSwipe.deltaX.value * 0.3)}px)` } : undefined);

// tapping a spending category opens its breakdown; the transaction list is the fallback
function openFlowNode(node: FlowNode): void {
    if (node.synthetic) {
        return;
    }

    const request = getFlowDrillRequest(node.id);

    if (request && drillSheet.value) {
        drillSheet.value.open(request);
        return;
    }

    const route = getFlowListRoute(node.id);

    if (route) {
        f7.views.main?.router.navigate(route);
    }
}

function formatFlowPercent(percent: number): string {
    return `${percent.toLocaleString(undefined, { maximumFractionDigits: 1 })}%`;
}

const weekCountName = computed<string>(() => weekCountOptions.value.find(item => item.type === weekCount.value)?.displayName ?? '');
const reversedWeekdayDays = computed(() => [ ...weekdayComparison.value.days ].reverse());
const reversedMonthlyTotals = computed(() => [ ...monthlyTotals.value ].reverse());

const maxWeekdayExpense = computed<number>(() => {
    let max = 0;

    for (const day of weekdayComparison.value.days) {
        max = Math.max(max, day.expense.toDoubleNumber());
    }

    return max;
});

function barWidth(expense: BigDecimal): number {
    if (maxWeekdayExpense.value <= 0) {
        return 0;
    }

    return Math.round(expense.toDoubleNumber() / maxWeekdayExpense.value * 100);
}

function changeClass(percent: number | null): string {
    if (percent === null || percent === 0) {
        return '';
    }

    // more spending is bad, less spending is good
    return percent > 0 ? 'text-color-red' : 'text-color-green';
}

function reload(done?: () => void): void {
    loadData().then(() => {
        done?.();
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

reload();
</script>

<style>
.reports-weekday-picker {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 4px;
}

.reports-bar-row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 0;
}

.reports-bar-value {
    min-width: 88px;
    text-align: right;
}

.reports-flow-row {
    display: block;
    padding: 10px 0;
    color: inherit;
    cursor: pointer;
}

.reports-flow-row-static {
    cursor: default;
}

.reports-flow-row:focus-visible {
    outline: 2px solid var(--f7-theme-color);
    outline-offset: 2px;
}

.reports-flow-nav {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    margin: 4px 16px;
}

.reports-flow-nav .link {
    min-width: 44px;
    min-height: 44px;
    justify-content: center;
}

.reports-flow-nav .disabled {
    opacity: 0.35;
}

.reports-flow-nav-month {
    flex: 1;
    text-align: center;
    font-weight: 600;
}

.reports-swipe-area {
    touch-action: pan-y;
    user-select: none;
}

.reports-slide-next-enter-active,
.reports-slide-next-leave-active,
.reports-slide-previous-enter-active,
.reports-slide-previous-leave-active {
    transition: opacity 180ms ease, transform 180ms ease;
}

.reports-slide-next-enter-from,
.reports-slide-previous-leave-to {
    opacity: 0;
    transform: translateX(24px);
}

.reports-slide-next-leave-to,
.reports-slide-previous-enter-from {
    opacity: 0;
    transform: translateX(-24px);
}

@media (prefers-reduced-motion: reduce) {
    .reports-slide-next-enter-active,
    .reports-slide-next-leave-active,
    .reports-slide-previous-enter-active,
    .reports-slide-previous-leave-active {
        transition: none;
    }
}

.reports-flow-row + .reports-flow-row {
    border-top: 1px solid rgba(127, 127, 127, 0.18);
}

.reports-flow-row-head {
    display: flex;
    align-items: baseline;
    gap: 8px;
    margin-bottom: 6px;
}

.reports-flow-row-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 600;
}

.reports-flow-row-value {
    font-variant-numeric: tabular-nums;
}

.reports-flow-row-percent {
    min-width: 44px;
    text-align: right;
    opacity: 0.7;
}

.reports-bar-label {
    min-width: 72px;
}

.reports-bar-track {
    flex: 1;
    height: 8px;
    border-radius: 4px;
    background-color: rgba(127, 127, 127, 0.15);
    overflow: hidden;
}

.reports-bar {
    height: 100%;
    border-radius: 4px;
}
</style>
