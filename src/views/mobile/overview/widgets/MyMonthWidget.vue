<template>
    <overview-block :title="title || tt('My month')" :href="calendarUrl" :link-text="tt('Calendar')"
                    :loading="loading && !store.loaded">
        <template v-if="store.loaded && !store.loadFailed">
            <div>
                <span class="home-month-amount text-expense">{{ formatCents(totals.expense) }}{{ totals.incomplete ? '+' : '' }}</span>
                <span class="home-month-unit">{{ tt('spent') }}</span>
            </div>

            <!-- Each day is narrower than a finger, so the whole chart opens the calendar. -->
            <a :href="calendarUrl" class="home-month-chart" :aria-label="tt('Calendar')">
                <span class="home-month-column" :key="bar.day" v-for="(bar, index) in bars">
                    <span class="home-month-peak" v-if="bar.cut">{{ formatShort(bar.amount) }}</span>
                    <span class="home-month-bar" :class="{ 'home-month-bar-today': bar.day === today, 'home-month-bar-empty': !bar.amount }"
                          :style="{ '--ebk-bar': index, height: bar.amount ? `${bar.height}%` : undefined }"></span>
                </span>
            </a>
            <div class="home-month-axis">
                <span v-if="today > 3">1</span>
                <span class="home-month-today" :style="{ insetInlineStart: `${(today - 0.5) * 100 / bars.length}%`, transform: `translateX(-${(today - 0.5) * 100 / bars.length}%)` }">
                    {{ tt('format.misc.todayDay', { day: today }) }}
                </span>
                <span class="home-month-last" v-if="today < bars.length - 3">{{ bars.length }}</span>
            </div>

            <div class="home-month-line">
                <span>{{ tt('Came in') }}</span>
                <span class="text-income">{{ formatCents(totals.income) }}</span>
            </div>
            <div class="home-month-line">
                <span>{{ tt('Came in minus spent') }}</span>
                <span :class="{ 'text-expense': totals.income < totals.expense }">{{ formatCents(totals.income - totals.expense) }}</span>
            </div>
            <div class="home-month-line">
                <span>{{ tt('format.misc.spentUntil', { date: previousDate }) }}</span>
                <span class="text-expense">{{ formatCents(previousTotals.expense) }}</span>
            </div>
        </template>
        <div class="home-empty" v-else-if="store.loaded">{{ tt('Unable to retrieve transaction overview') }}</div>
    </overview-block>
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useHomeAmount } from './useHomeAmount.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useFinanceMonthStore } from '@/stores/financeMonth.ts';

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

defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, getCurrentLanguageTag, formatDateTimeToLongMonthDay } = useI18n();
const { formatCents } = useHomeAmount();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const exchangeRatesStore = useExchangeRatesStore();
const store = useFinanceMonthStore();

const calendarUrl = '/transaction/list?root=1&pageType=1&dateType=7';

const monthStart = getThisMonthFirstUnixTime();
const dayCount = Math.round((getUnixTimeAfterUnixTime(monthStart, 1, 'months') - monthStart) / 86400);
const today = Math.floor((getTodayFirstUnixTime() - monthStart) / 86400) + 1;
const previousDate = formatDateTimeToLongMonthDay(parseDateTimeFromUnixTime(getUnixTimeBeforeUnixTime(getTodayLastUnixTime(), 1, 'months')))
    .replace(/ de \p{Lu}/u, part => part.toLocaleLowerCase());

function convert(amount: number, currency: string): number | null {
    const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(amount), currency, userStore.currentUserDefaultCurrency);
    return exchanged ? Math.trunc(Number(exchanged.toString())) : null;
}

const totals = computed<MonthTotals>(() => summarizeMonth(store.thisMonth, dayCount, convert));
const previousTotals = computed<MonthTotals>(() => summarizeMonth(store.previousMonth, 31, convert));
const bars = computed<DayBar[]>(() => getDayBars(totals.value.days));

// the value on top of a cut bar, short enough not to cover the total
function formatShort(cents: number): string {
    if (!settingsStore.appSettings.showAmountInHomePage) {
        return DISPLAY_HIDDEN_AMOUNT;
    }

    return new Intl.NumberFormat(getCurrentLanguageTag(), { notation: 'compact', maximumFractionDigits: 1 }).format(cents / 100);
}
</script>

<style>
.home-month-amount {
    font-size: 32px;
    line-height: 38px;
    font-weight: 700;
    white-space: nowrap;
}

.home-month-unit {
    margin-inline-start: 6px;
    color: var(--f7-list-item-footer-text-color);
}

.home-month-chart {
    display: flex;
    gap: 2px;
    height: 64px;
    margin-top: 16px;
}

.home-month-column {
    position: relative;
    display: flex;
    flex: 1 1 0;
    flex-direction: column;
    justify-content: flex-end;
}

.home-month-bar {
    display: block;
    border-radius: 2px 2px 0 0;
    background: rgba(var(--f7-theme-color-rgb), 0.55);
}

.home-month-bar-today {
    background: var(--f7-theme-color);
}

.home-month-bar-empty {
    height: 2px;
    background: rgba(128, 128, 150, 0.25);
}

.home-month-peak {
    position: absolute;
    top: 0;
    left: 50%;
    transform: translate(-50%, -100%);
    font-size: 11px;
    color: var(--f7-list-item-footer-text-color);
    white-space: nowrap;
}

.home-month-axis {
    position: relative;
    display: flex;
    min-height: 18px;
    margin-bottom: 4px;
    font-size: 11px;
}

.home-month-today {
    position: absolute;
    white-space: nowrap;
}

.home-month-last {
    margin-inline-start: auto;
}

.home-month-line {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    padding: 6px 0;
    font-size: 14px;
    border-top: 1px solid var(--f7-list-item-border-color);
}

/* the days grow from the first to the last */
:root:not(.ebk-still) .page:not([data-ebk-left]) .home-month-chart .home-month-bar {
    animation-delay: calc(var(--ebk-bar) * 6ms);
}
</style>
