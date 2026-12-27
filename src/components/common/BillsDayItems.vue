<template>
    <div class="bills-day">
        <div class="bills-day__title">{{ title }}</div>
        <div class="bills-day__empty" v-if="items.length < 1">{{ tt(day ? 'Nothing due on this day' : 'Pick a day to see what is due') }}</div>
        <div class="bills-day__item" :class="{ 'bills-day__item--paid': item.paid, 'bills-day__item--overdue': item.overdue }" :key="item.key" v-for="item in items">
            <span class="bills-dot" :class="`bills-dot--${item.kind}`"></span>
            <div class="bills-day__main">
                <div class="bills-day__name">{{ item.name }}</div>
                <div class="bills-day__meta">
                    {{ kindLabel(item.kind) }}<template v-if="item.overdue"> · <span class="bills-text-expense">{{ tt('Overdue') }}</span></template>
                </div>
            </div>
            <div class="bills-day__amount" :class="{ 'bills-text-expense': !item.paid && item.amount > 0 }">{{ formatCents(item.amount, item.currency) }}</div>
            <div class="bills-day__action">
                <slot name="action" :item="item"></slot>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getYearMonthDayDateTime } from '@/lib/datetime.ts';
import type { BillsCalendarItem, BillsCalendarItemKind } from '@/lib/bills_calendar.ts';

const props = defineProps<{
    year: number;
    month: number;
    day: number | null;
    items: BillsCalendarItem[];
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const title = computed<string>(() => props.day
    ? tt('format.misc.billsDayTitle', { date: formatDateTimeToShortDate(getYearMonthDayDateTime(props.year, props.month, props.day)) })
    : tt('Bills and statements'));

function kindLabel(kind: BillsCalendarItemKind): string {
    return kind === 'bill' ? tt('Bill') : kind === 'statement' ? tt('Statement') : tt('Installment');
}

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}
</script>

<style>
.bills-day__title {
    font-weight: 700;
    font-size: 16px;
    margin-bottom: 8px;
}

.bills-day__empty {
    font-size: 14px;
    opacity: 0.7;
    padding: 12px 0;
}

.bills-day__item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 0;
    border-top: 1px solid color-mix(in srgb, currentColor 10%, transparent);
}

.bills-day__item:first-of-type {
    border-top: 0;
}

.bills-day__main {
    flex: 1;
    min-width: 0;
}

.bills-day__name {
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.bills-day__meta {
    font-size: 12px;
    opacity: 0.75;
}

.bills-day__amount {
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
}

.bills-day__item--paid .bills-day__name,
.bills-day__item--paid .bills-day__amount {
    opacity: 0.6;
}

.bills-day__action {
    flex: none;
    min-width: 48px;
    display: flex;
    justify-content: flex-end;
}
</style>
