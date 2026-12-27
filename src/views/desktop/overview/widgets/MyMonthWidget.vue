<template>
    <v-card class="overview-widget month-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('My month')" :icon="mdiCalendarMonthOutline">
                <v-btn density="compact" variant="text" size="small" class="text-none" color="primary"
                       to="/transaction/list?pageType=1" :disabled="editing">{{ tt('Calendar') }}</v-btn>
            </overview-widget-header>
        </template>

        <v-card-text class="overview-widget__body month-widget__body">
            <template v-if="store.loaded && !store.loadFailed">
                <div class="month-widget__total">
                    <span class="month-widget__amount overview-widget__amount text-expense">{{ formatCents(totals.expense) }}{{ totals.incomplete ? '+' : '' }}</span>
                    <span class="text-medium-emphasis text-body-2">{{ tt('spent') }}</span>
                </div>

                <div class="month-widget__chart">
                    <component :is="bar.amount && !editing ? 'router-link' : 'span'" class="month-widget__column"
                               :key="bar.day" v-for="(bar, index) in bars"
                               :to="bar.amount && !editing ? getDayUrl(bar.day) : undefined"
                               :title="`${bar.day}: ${formatCents(bar.amount)}`"
                               :aria-label="bar.amount ? `${bar.day}: ${formatCents(bar.amount)}` : undefined">
                        <span class="month-widget__peak text-caption text-medium-emphasis" v-if="bar.cut">{{ formatShort(bar.amount) }}</span>
                        <span class="month-widget__bar" :class="{ 'month-widget__bar-today': bar.day === today, 'month-widget__bar-empty': !bar.amount }"
                              :style="{ '--ebk-bar': index, height: bar.amount ? `${bar.height}%` : undefined }"></span>
                    </component>
                </div>
                <div class="month-widget__axis text-caption text-medium-emphasis">
                    <span v-if="today > 3">1</span>
                    <span class="month-widget__today" :style="{ insetInlineStart: `${(today - 0.5) * 100 / bars.length}%`, transform: `translateX(-${(today - 0.5) * 100 / bars.length}%)` }">
                        {{ tt('format.misc.todayDay', { day: today }) }}
                    </span>
                    <span class="ms-auto" v-if="today < bars.length - 3">{{ bars.length }}</span>
                </div>

                <div class="month-widget__line">
                    <span>{{ tt('Came in') }}</span>
                    <span class="overview-widget__amount text-income">{{ formatCents(totals.income) }}</span>
                </div>
                <div class="month-widget__line">
                    <span>{{ tt('Came in minus spent') }}</span>
                    <span class="overview-widget__amount" :class="{ 'text-expense': totals.income < totals.expense }">{{ formatCents(totals.income - totals.expense) }}</span>
                </div>
                <div class="month-widget__line">
                    <span>{{ tt('format.misc.spentUntil', { date: previousDate }) }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(previousTotals.expense) }}</span>
                </div>
            </template>
            <div class="overview-widget__empty" v-else-if="store.loaded">
                <v-icon :icon="mdiCalendarMonthOutline" size="32" />
                <span>{{ tt('Unable to retrieve transaction overview') }}</span>
            </div>
            <div v-else>
                <v-skeleton-loader class="skeleton-no-margin py-3" type="text" :key="idx" :loading="true" v-for="idx in 3"></v-skeleton-loader>
            </div>
        </v-card-text>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useFinanceMonthStore } from '@/stores/financeMonth.ts';

import { DateRange } from '@/core/datetime.ts';
import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import {
    parseDateTimeFromUnixTime,
    getThisMonthFirstUnixTime,
    getTodayFirstUnixTime,
    getTodayLastUnixTime,
    getUnixTimeAfterUnixTime,
    getUnixTimeBeforeUnixTime
} from '@/lib/datetime.ts';
import { type MonthTotals, type DayBar, summarizeMonth, getDayBars } from '@/lib/finance/month.ts';

import { mdiCalendarMonthOutline } from '@mdi/js';

defineProps<{
    loading: boolean;
    editing?: boolean;
    title?: string;
}>();

const { tt, getCurrentLanguageTag, formatDateTimeToLongMonthDay, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const exchangeRatesStore = useExchangeRatesStore();
const overviewStore = useOverviewStore();
const store = useFinanceMonthStore();

const monthStart = getThisMonthFirstUnixTime();
const dayCount = Math.round((getUnixTimeAfterUnixTime(monthStart, 1, 'months') - monthStart) / 86400);
const today = Math.floor((getTodayFirstUnixTime() - monthStart) / 86400) + 1;
const previousDate = formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(getUnixTimeBeforeUnixTime(getTodayLastUnixTime(), 1, 'months')));

function convert(amount: number, currency: string): number | null {
    const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(amount), currency, userStore.currentUserDefaultCurrency);
    return exchanged ? Math.trunc(Number(exchanged.toString())) : null;
}

const totals = computed<MonthTotals>(() => summarizeMonth(store.thisMonth, dayCount, convert));
const previousTotals = computed<MonthTotals>(() => summarizeMonth(store.previousMonth, 31, convert));
const bars = computed<DayBar[]>(() => getDayBars(totals.value.days));

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

// the value on top of a cut bar, short enough not to cover the total
function formatShort(cents: number): string {
    if (!settingsStore.appSettings.showAmountInHomePage) {
        return DISPLAY_HIDDEN_AMOUNT;
    }

    return new Intl.NumberFormat(getCurrentLanguageTag(), { notation: 'compact', maximumFractionDigits: 1 }).format(cents / 100);
}

function getDayUrl(day: number): string {
    const minTime = getUnixTimeAfterUnixTime(monthStart, day - 1, 'days');
    const maxTime = getUnixTimeBeforeUnixTime(getUnixTimeAfterUnixTime(minTime, 1, 'days'), 1, 'seconds');
    return `/transaction/list?${overviewStore.getTransactionListPageParams({ dateType: DateRange.Custom.type, minTime, maxTime })}`;
}
</script>

<style scoped>
.month-widget__body {
    display: flex;
    flex-direction: column;
}

.month-widget__total {
    display: flex;
    align-items: baseline;
    gap: 8px;
}

.month-widget__amount {
    font-size: 1.75rem;
    font-weight: 700;
    line-height: 1.2;
}

.month-widget__chart {
    display: flex;
    flex: 1 1 0;
    align-items: stretch;
    gap: 2px;
    min-height: 24px;
    /* room for the value written on top of a cut bar */
    padding-block-start: 16px;
}

.month-widget__column {
    position: relative;
    display: flex;
    flex: 1 1 0;
    flex-direction: column;
    justify-content: flex-end;
    align-items: stretch;
}

.month-widget__bar {
    display: block;
    border-radius: 2px 2px 0 0;
    background: rgba(var(--v-theme-primary), 0.55);
    /* the days grow from the first to the last */
    animation-delay: calc(var(--ebk-bar) * 6ms);
}

.month-widget__bar-today {
    background: rgb(var(--v-theme-primary));
}

.month-widget__bar-empty {
    height: 2px;
    background: rgba(var(--v-theme-on-surface), 0.12);
}

.month-widget__peak {
    position: absolute;
    inset-block-start: 0;
    inset-inline-start: 50%;
    transform: translate(-50%, -100%);
    white-space: nowrap;
}

.month-widget__axis,
.month-widget__line {
    align-items: baseline;
    display: flex;
    justify-content: space-between;
    gap: 8px;
}

.month-widget__axis {
    position: relative;
    min-height: 1.1rem;
    line-height: 1.1rem;
}

.month-widget__today {
    position: absolute;
    white-space: nowrap;
}

.month-widget__line {
    align-items: baseline;
    font-size: 0.85rem;
    line-height: 1.4rem;
}
</style>
