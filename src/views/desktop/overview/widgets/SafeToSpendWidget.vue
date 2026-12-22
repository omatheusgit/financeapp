<template>
    <v-card class="overview-widget safe-to-spend-widget h-100" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Safe to spend')" :icon="mdiWalletOutline" />
        </template>

        <v-card-text class="overview-widget__body safe-to-spend-widget__body">
            <template v-if="forecast">
                <div class="safe-to-spend-widget__amount overview-widget__amount" :class="{ 'text-expense': forecast.safeToSpend < 0 }">
                    {{ formatCents(forecast.safeToSpend) }}
                </div>
                <div class="safe-to-spend-widget__per-day text-medium-emphasis">
                    <template v-if="forecast.perDay > 0">{{ tt('format.misc.safePerDay', { amount: formatCents(forecast.perDay) }) }}</template>
                    <template v-else>{{ tt('Nothing left to spend this month') }}</template>
                </div>

                <div class="safe-to-spend-widget__bar" role="img" :aria-label="tt('Safe to spend')">
                    <span class="safe-to-spend-widget__segment bg-primary" :style="{ width: `${segments.safe}%` }"></span>
                    <span class="safe-to-spend-widget__segment bg-warning" :style="{ width: `${segments.bills}%` }"></span>
                    <span class="safe-to-spend-widget__segment bg-secondary" :style="{ width: `${segments.statements}%` }"></span>
                    <span class="safe-to-spend-widget__segment bg-primary-darken-1" :style="{ width: `${segments.installments}%` }"></span>
                </div>

                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-primary"></span>
                    <span class="flex-grow-1">{{ tt('Available balance') }}</span>
                    <span class="overview-widget__amount">{{ formatCents(forecast.available) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-warning"></span>
                    <span class="flex-grow-1">{{ tt('Bills to pay') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.unpaidBills) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-secondary"></span>
                    <span class="flex-grow-1">{{ tt('Statements to pay') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.unpaidStatements) }}</span>
                </div>
                <div class="safe-to-spend-widget__line" v-if="forecast.unpaidInstallments">
                    <span class="safe-to-spend-widget__dot bg-primary-darken-1"></span>
                    <span class="flex-grow-1">{{ tt('Installments to pay') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.unpaidInstallments) }}</span>
                </div>
                <div class="text-caption text-medium-emphasis mt-1" v-if="forecast.skippedCurrencies.length">
                    {{ tt('format.misc.safeSkippedCurrencies', { currencies: forecast.skippedCurrencies.join(', ') }) }}
                </div>
            </template>

            <div class="overview-widget__empty" v-else-if="!loading && loadFailed">
                <v-icon :icon="mdiWalletOutline" size="32" />
                <span>{{ tt('Unable to retrieve safe to spend') }}</span>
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
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getSafeToSpendSegments, type SafeToSpendSegments } from '@/lib/finance/forecast.ts';

import { mdiWalletOutline } from '@mdi/js';

defineProps<{
    loading: boolean;
    editing?: boolean;
    title?: string;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const safeToSpendStore = useFinanceSafeToSpendStore();

const forecast = computed<SafeToSpendResponse | null>(() => safeToSpendStore.forecast);
const loadFailed = computed<boolean>(() => safeToSpendStore.loadFailed);
const segments = computed<SafeToSpendSegments>(() => forecast.value ? getSafeToSpendSegments(forecast.value) : { safe: 0, bills: 0, statements: 0, installments: 0 });

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, forecast.value?.currency ?? '');
}
</script>

<style scoped>
.safe-to-spend-widget__body {
    display: flex;
    flex-direction: column;
    gap: 4px;
    /* "safe": when the card is too short the overflow goes to the bottom, never above the amount. */
    justify-content: safe center;
}

.safe-to-spend-widget__amount {
    font-size: 2rem;
    font-weight: 700;
    line-height: 1.15;
}

.safe-to-spend-widget__per-day {
    font-size: 0.85rem;
}

.safe-to-spend-widget__bar {
    display: flex;
    overflow: hidden;
    height: 6px;
    margin-block: 8px 6px;
    border-radius: 3px;
    background: rgba(var(--v-theme-on-surface), 0.1);
}

.safe-to-spend-widget__segment {
    display: block;
    height: 100%;
}

.safe-to-spend-widget__line {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 0.85rem;
}

.safe-to-spend-widget__dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
}

/* The dashboard rows follow the window height, so short windows get a tighter card. */
@media (min-width: 1280px) and (max-height: 880px) {
    .safe-to-spend-widget__body {
        gap: 1px;
        padding-block-end: 8px;
    }

    .safe-to-spend-widget__amount {
        flex: 0 0 auto;
        font-size: 1.5rem;
    }

    .safe-to-spend-widget__per-day,
    .safe-to-spend-widget__line {
        font-size: 0.75rem;
        line-height: 1.35;
    }

    .safe-to-spend-widget__bar {
        flex: 0 0 auto;
        margin-block: 4px 3px;
    }
}
</style>
