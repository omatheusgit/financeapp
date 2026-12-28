<template>
    <f7-page ptr class="reports-page" @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Reports')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/reports" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/reports" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block class="margin-vertical-half reports-company-note" v-if="hasCompanyAccount">
            <small>{{ tt('The company account is left out of these numbers. What it pays you counts as inflow.') }}</small>
        </f7-block>

        <f7-block-title>{{ tt('Where the money went') }}</f7-block-title>
        <div class="reports-flow-nav">
            <f7-link icon-only icon-f7="chevron_left" :aria-label="tt('Previous month')"
                     :class="{ disabled: flowLoading || !canShiftFlowBack }" @click="moveFlowMonth(-1)"></f7-link>
            <f7-link class="reports-flow-nav-month" aria-live="polite" @click="showFlowMonthPopup = true">{{ flowMonthName }}</f7-link>
            <f7-link icon-only icon-f7="chevron_right" :aria-label="tt('Next month')"
                     :class="{ disabled: flowLoading || !canShiftFlowForward }" @click="moveFlowMonth(1)"></f7-link>
        </div>
        <list-item-selection-popup value-type="item" key-field="value" value-field="value"
                                   title-field="title" :title="tt('Month')"
                                   :items="flowMonthOptions"
                                   v-model:show="showFlowMonthPopup"
                                   :model-value="flowMonth"
                                   @update:model-value="chooseFlowMonth($event as string)">
        </list-item-selection-popup>
        <f7-block strong inset ref="totals" class="margin-vertical-half reports-totals" data-tour="totals"
                  :class="{ 'skeleton-text': !arrived, 'reports-stale': stale }">
            <div>
                <small>{{ tt('Inflows') }}</small>
                <b :style="{ color: amountColors.incomeAmountColor }">{{ formatCentavos(flow.incomeTotal) }}</b>
            </div>
            <div>
                <small>{{ tt('Outflows') }}</small>
                <b :style="{ color: amountColors.expenseAmountColor }">{{ formatCentavos(flow.expenseTotal) }}</b>
            </div>
            <div>
                <small>{{ tt('Left over') }}</small>
                <b :class="{ 'text-color-red': flow.incomeTotal < flow.expenseTotal }">{{ formatCentavos(flow.incomeTotal - flow.expenseTotal) }}</b>
            </div>
        </f7-block>
        <f7-block strong inset ref="flowList" class="margin-vertical-half reports-flow-list reports-swipe-area"
                  :class="{ 'skeleton-text': !arrived, 'reports-grown': grown, 'reports-stale': stale, 'reports-swipe-dragging': flowSwipe.dragging.value }"
                  :style="swipeStyle" v-bind="flowSwipe.handlers">
            <div aria-hidden="true" class="reports-skeleton" v-if="!arrived">
                <div class="reports-flow-row" :key="index" v-for="index in 3">
                    <div class="reports-flow-row-head">
                        <span class="reports-flow-row-name">Category name</span>
                        <span class="reports-flow-row-value">0000,00</span>
                    </div>
                    <div class="reports-bar-track"></div>
                </div>
            </div>
            <template v-else>
                <div v-if="flowFailed && !flowLoading">{{ tt('Could not load the flow of this month.') }}</div>
                <div v-else-if="!spendingRows.length && !flowLoading">{{ tt('No spending in this month.') }}</div>
                <small class="reports-comparison" v-else>{{ comparisonText }}</small>
                <div class="reports-flow-row ebk-press" role="button" tabindex="0" :key="row.id" v-for="row in spendingRows"
                     @click="openCategory(row.id)" @keydown.enter.prevent="openCategory(row.id)">
                    <div class="reports-flow-row-head">
                        <span class="reports-flow-row-name">{{ getCategory(row.id)?.name ?? '-' }}</span>
                        <span class="reports-flow-row-value">{{ formatCentavos(row.cents) }}</span>
                        <small class="reports-flow-row-percent" :class="changeClass(row.changePercent)">{{ row.changePercent === null ? tt('newSpending') : formatChange(row.changePercent) }}</small>
                    </div>
                    <div class="reports-bar-track">
                        <div class="reports-bar" :style="{ transform: barShift(Math.max(2, row.percent)), backgroundColor: 'var(--f7-theme-color)' }"></div>
                    </div>
                </div>
            </template>
        </f7-block>
        <category-drill-sheet-mobile ref="drillSheet" />

        <f7-block-title>{{ tt('Month by month') }}</f7-block-title>
        <f7-block class="margin-vertical-half">
            <f7-button small outline :disabled="loading || !monthlyTotals.length" :text="tt('Export CSV')" @click="exportMonthlyCsv"></f7-button>
        </f7-block>
        <f7-list strong inset dividers class="margin-vertical-half" v-if="hasPaymentMonths">
            <f7-list-item :title="tt('Show by payment month')">
                <template #after>
                    <f7-toggle :checked="showPaymentMonth" @toggle:change="showPaymentMonth = $event" />
                </template>
            </f7-list-item>
        </f7-list>
        <f7-block class="margin-vertical-half" v-if="monthlyTotals.length > 1">
            <small class="reports-comparison">{{ runningMonthHint }}</small>
        </f7-block>
        <f7-block class="margin-vertical-half" v-if="showPaymentMonth">
            <small>{{ tt('paymentMonthHint') }}</small>
            <f7-link href="/finance/bills" v-if="unconfiguredCardPurchases">{{ tt('cashBasisUnconfigured', { count: unconfiguredCardPurchases }) }}</f7-link>
        </f7-block>
        <f7-list strong inset dividers class="margin-vertical-half" :class="{ 'skeleton-text': loading && !monthlyTotals.length }">
            <template v-if="loading && !monthlyTotals.length">
                <f7-list-item aria-hidden="true" class="list-item-with-header-and-title" header="Month name" title="Left over: 0000,00"
                              footer="Inflows 0000,00 · Outflows 0000,00" :key="index" v-for="index in 3" />
            </template>
            <f7-list-item class="list-item-with-header-and-title" :key="month.month" v-for="month in reversedMonthlyTotals"
                          :header="formatMonth(month.month)">
                <template #title>
                    <span :class="{ 'text-color-red': month.net.isNegative() }">{{ tt('Left over') }}: {{ formatAmount(month.net) }}</span>
                </template>
                <template #footer>
                    <span :style="{ color: amountColors.incomeAmountColor }">{{ tt('Inflows') }} {{ formatAmount(month.income) }}</span>
                    <span> · </span>
                    <span :style="{ color: amountColors.expenseAmountColor }">{{ tt('Outflows') }} {{ formatAmount(month.expense) }}</span>
                    <div v-if="showPaymentMonth">{{ tt('cashBasisCash') }}: {{ formatPaymentMonth(month.month) }}</div>
                </template>
                <template #after>
                    <span :class="changeClass(month.expenseChangePercent)">{{ formatChange(month.expenseChangePercent) }}</span>
                </template>
            </f7-list-item>
        </f7-list>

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

        <f7-list strong inset dividers accordion-list class="margin-vertical reports-compare" :class="{ 'reports-grown': compareGrown }">
            <f7-list-item accordion-item :title="tt('Compare days')" @accordion:opened="markCompareGrown">
                <f7-accordion-content>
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
            <div class="reports-bar-row" :key="index" v-for="(day, index) in reversedWeekdayDays">
                <span class="reports-bar-label">{{ formatDate(day.date) }}</span>
                <div class="reports-bar-track">
                    <div class="reports-bar" :style="{ transform: barShift(barWidth(day.expense)), backgroundColor: amountColors.expenseAmountColor }"></div>
                </div>
                <span class="reports-bar-value" :class="{ 'text-bold': day.date === weekdayComparison.highestExpenseDate }">{{ formatAmount(day.expense) }}</span>
            </div>
        </f7-block>

                </f7-accordion-content>
            </f7-list-item>
            <f7-list-item accordion-item :title="tt('Day against day')">
                <f7-accordion-content>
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

                </f7-accordion-content>
            </f7-list-item>
        </f7-list>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import { CategoryType } from '@/core/category.ts';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import CategoryDrillSheetMobile from '@/components/mobile/CategoryDrillSheetMobile.vue';

import { ref, computed, watch, nextTick, onBeforeUnmount, useTemplateRef, type ComponentPublicInstance } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useReportsPageBase } from '@/views/base/finance/ReportsPageBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';

import type { BigDecimal } from '@/core/numeral.ts';

import { getCategoryIconType } from '@/lib/icon.ts';
import { getMonthDeltaOfSwipe } from '@/lib/category_drill.ts';
import { useSwipeCard } from '@/lib/swipe_card.ts';
import { getCategoryTone } from '@/lib/tone.ts';

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const environmentsStore = useEnvironmentsStore();

const {
    loading,
    hasCompanyAccount,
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
    runningMonthHint,
    hasPaymentMonths,
    showPaymentMonth,
    unconfiguredCardPurchases,
    getPaymentMonthAmount,
    categoryRows,
    categoryRowsLoading,
    flowMonth,
    flowMonthOptions,
    flow,
    flowLoading,
    flowFailed,
    spendingRows,
    comparisonText,
    business,
    businessFailed,
    hasBusiness,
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
    formatCentavos,
    exportMonthlyCsv,
    loadData
} = useReportsPageBase(() => environmentsStore.framework7DarkMode || false);

const showWeekCountPopup = ref<boolean>(false);
const showFlowMonthPopup = ref<boolean>(false);

const flowMonthName = computed<string>(() => flowMonthOptions.value.find(item => item.value === flowMonth.value)?.title ?? '');
const drillSheet = useTemplateRef<InstanceType<typeof CategoryDrillSheetMobile>>('drillSheet');
const slideDirection = ref<'next' | 'previous'>('next');
const totals = useTemplateRef<ComponentPublicInstance>('totals');
const flowList = useTemplateRef<ComponentPublicInstance>('flowList');

// The bars fill once, when the first month arrives. After that they only go from the old value to
// the new one.
const GROW_DURATION: number = 600;
const arrived = ref<boolean>(false);
const grown = ref<boolean>(false);
const compareGrown = ref<boolean>(false);
const shownMonth = ref<string>(flowMonth.value);
// the numbers on screen are still the ones of the month left behind
const stale = computed<boolean>(() => arrived.value && shownMonth.value !== flowMonth.value);
let grownTimer: number = 0;
let compareTimer: number = 0;

function chooseFlowMonth(month: string): void {
    slideDirection.value = month > flowMonth.value ? 'next' : 'previous';
    flowMonth.value = month;
}

function moveFlowMonth(delta: -1 | 1): void {
    slideDirection.value = delta > 0 ? 'next' : 'previous';
    shiftFlowMonth(delta);
}

// a horizontal drag on the list changes the month; a vertical drag still scrolls the page (touch-action: pan-y)
const flowSwipe = useSwipeCard(decision => moveFlowMonth(getMonthDeltaOfSwipe(decision)), { allowOnInteractive: true });
const swipeStyle = computed(() => flowSwipe.dragging.value && flowSwipe.deltaX.value !== 0 ? { transform: `translateX(${Math.round(flowSwipe.deltaX.value * 0.3)}px)` } : undefined);

// tapping a spending category opens its breakdown; the transaction list is the fallback
function openCategory(categoryId: string): void {
    const request = getFlowDrillRequest(categoryId);

    if (request && drillSheet.value) {
        drillSheet.value.open(request);
        return;
    }

    const route = getFlowListRoute(categoryId);

    if (route) {
        f7.views.main?.router.navigate(route);
    }
}

// the bar is as wide as its track and slides in from the left, which keeps its round end
function barShift(percent: number): string {
    return `translate3d(${percent - 100}%, 0, 0)`;
}

function showArrived(): void {
    if (!arrived.value) {
        arrived.value = true;
        grownTimer = window.setTimeout(() => grown.value = true, GROW_DURATION);
    }
}

function markCompareGrown(): void {
    window.clearTimeout(compareTimer);
    compareTimer = window.setTimeout(() => compareGrown.value = true, GROW_DURATION);
}

// Another month comes in from the side it was asked from, as a whole and without rebuilding.
function fadeInOtherMonth(): void {
    if (document.documentElement.classList.contains('ebk-still') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    const from = slideDirection.value === 'next' ? 24 : -24;

    for (const block of [ totals.value, flowList.value ]) {
        block?.$el.animate([{ opacity: 0, transform: `translateX(${from}px)` }, { opacity: 1, transform: 'none' }],
            { duration: 160, easing: 'ease-out' });
    }
}

watch(flowLoading, isLoading => {
    if (isLoading) {
        return;
    }

    const changedMonth = arrived.value && shownMonth.value !== flowMonth.value;
    shownMonth.value = flowMonth.value;
    showArrived();

    if (changedMonth) {
        nextTick(fadeInOtherMonth);
    }
});

onBeforeUnmount(() => {
    window.clearTimeout(grownTimer);
    window.clearTimeout(compareTimer);
});

function formatPaymentMonth(month: string): string {
    const cents = getPaymentMonthAmount(month);
    return cents === null ? '-' : formatCentavos(cents);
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
        // without the history the month is never asked for: do not leave the placeholder forever
        showArrived();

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

.reports-stale {
    opacity: 0.55;
    pointer-events: none;
}

.reports-skeleton .reports-flow-row + .reports-flow-row {
    border-top: 0;
}

@media (prefers-reduced-motion: no-preference) {
    /* Titles and the month arrows rise with the blocks the base already brings in. */
    :root:not(.ebk-still) .reports-page:not([data-ebk-entered], [data-ebk-slide]) .page-content {
        > .block-title,
        > .reports-flow-nav {
            animation: ebk-rise 240ms var(--ebk-enter) var(--ebk-step-delay, 0ms) backwards;
        }
    }

    :root:not(.ebk-still) .reports-page .reports-bar {
        transition: transform 500ms var(--ebk-glide);
    }

    :root:not(.ebk-still) .reports-page .reports-flow-list:not(.reports-grown) .reports-bar,
    :root:not(.ebk-still) .reports-page .reports-compare:not(.reports-grown) .accordion-item-opened .reports-bar {
        animation: ebk-fill 500ms var(--ebk-glide) backwards;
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
    min-width: 52px;
    text-align: right;
}

.reports-totals {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 8px;
}

.reports-totals b {
    white-space: nowrap;
}

.reports-totals > div {
    display: flex;
    flex-direction: column;
}

.reports-comparison {
    display: block;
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
    width: 100%;
    height: 100%;
    border-radius: 4px;
}
</style>
