<template>
    <overview-block :title="title || tt('Income and Expense Trends')" :loading="loading && !months.length">
        <div class="home-trend" :key="month.startTime" v-for="month in months">
            <span class="home-trend-month">{{ month.label }}</span>
            <div class="home-trend-bars">
                <div class="home-trend-row">
                    <span class="home-trend-bar home-trend-income" :style="{ width: `${month.incomeWidth}%` }"></span>
                    <span class="home-trend-amount text-income">{{ formatCents(month.income) }}</span>
                </div>
                <div class="home-trend-row">
                    <span class="home-trend-bar home-trend-expense" :style="{ width: `${month.expenseWidth}%` }"></span>
                    <span class="home-trend-amount text-expense">{{ formatCents(month.expense) }}</span>
                </div>
            </div>
        </div>
        <div class="home-empty" v-if="!loading && !months.length">{{ tt('No data') }}</div>
    </overview-block>
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useHomeAmount } from './useHomeAmount.ts';

import { useOverviewStore } from '@/stores/overview.ts';

import { LATEST_12MONTHS_TRANSACTION_AMOUNTS_REQUEST_TYPES } from '@/models/transaction.ts';

import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, getAllLongMonthNames } = useI18n();
const { formatCents } = useHomeAmount();

const overviewStore = useOverviewStore();

// The last three months, this one included.
const months = computed(() => {
    const overview = overviewStore.transactionOverview;

    if (!overview?.thisMonth?.valid) {
        return [];
    }

    const names = getAllLongMonthNames();
    const data = [];

    for (const type of LATEST_12MONTHS_TRANSACTION_AMOUNTS_REQUEST_TYPES) {
        const range = overviewStore.transactionDataRange[type];

        if (range) {
            data.push({
                startTime: range.startTime,
                label: (names[parseDateTimeFromUnixTime(range.startTime).getGregorianCalendarMonth() - 1] ?? '').slice(0, 3),
                income: Number(overview[type]?.incomeAmount?.toString() ?? 0),
                expense: Number(overview[type]?.expenseAmount?.toString() ?? 0)
            });
        }
    }

    const last = data.sort((a, b) => a.startTime - b.startTime).slice(-3);
    const max = Math.max(1, ...last.map(item => Math.max(item.income, item.expense)));

    return last.map(item => ({ ...item, incomeWidth: item.income * 55 / max, expenseWidth: item.expense * 55 / max }));
});
</script>

<style>
.home-trend {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 0;
}

.home-trend-month {
    width: 32px;
    font-size: 13px;
    text-transform: capitalize;
    color: var(--f7-list-item-footer-text-color);
}

.home-trend-bars {
    flex: 1;
    min-width: 0;
}

.home-trend-row {
    display: flex;
    align-items: center;
    gap: 8px;
}

.home-trend-bar {
    display: block;
    height: 8px;
    min-width: 2px;
    border-radius: 4px;
}

.home-trend-income {
    background: var(--f7-color-green);
}

.home-trend-expense {
    background: var(--f7-color-red);
}

.home-trend-amount {
    font-size: 12px;
    white-space: nowrap;
}
</style>
