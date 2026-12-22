<template>
    <f7-card class="safe-to-spend-widget no-margin-top margin-bottom" :class="{ 'skeleton-text': loading && !forecast }">
        <f7-card-content>
            <div class="safe-to-spend-widget__title" v-if="showTitle">{{ title || tt('Safe to spend') }}</div>

            <template v-if="forecast">
                <div class="safe-to-spend-widget__amount" :class="{ 'text-expense': forecast.safeToSpend < 0 }">
                    {{ formatCents(forecast.safeToSpend) }}
                </div>
                <div class="safe-to-spend-widget__per-day">
                    <template v-if="forecast.perDay > 0">{{ tt('format.misc.safePerDay', { amount: formatCents(forecast.perDay) }) }}</template>
                    <template v-else>{{ tt('Nothing left to spend this month') }}</template>
                </div>

                <div class="safe-to-spend-widget__bar" role="img" :aria-label="tt('Safe to spend')">
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-safe" :style="{ width: `${segments.safe}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-bills" :style="{ width: `${segments.bills}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-statements" :style="{ width: `${segments.statements}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-installments" :style="{ width: `${segments.installments}%` }"></span>
                </div>

                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-safe"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Available balance') }}</span>
                    <span>{{ formatCents(forecast.available) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-bills"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Bills to pay') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.unpaidBills) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-statements"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Statements to pay') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.unpaidStatements) }}</span>
                </div>
                <div class="safe-to-spend-widget__line" v-if="forecast.unpaidInstallments">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-installments"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Installments to pay') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.unpaidInstallments) }}</span>
                </div>
                <div class="safe-to-spend-widget__note" v-if="forecast.skippedCurrencies.length">
                    {{ tt('format.misc.safeSkippedCurrencies', { currencies: forecast.skippedCurrencies.join(', ') }) }}
                </div>
            </template>

            <template v-else-if="loading">
                <div class="safe-to-spend-widget__amount">R$ 0,00</div>
                <div class="safe-to-spend-widget__per-day">0,00 per day until the end of the month</div>
                <div class="safe-to-spend-widget__bar"></div>
            </template>

            <div class="safe-to-spend-widget__per-day" v-else-if="loadFailed">{{ tt('Unable to retrieve safe to spend') }}</div>
        </f7-card-content>
    </f7-card>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getSafeToSpendSegments, type SafeToSpendSegments } from '@/lib/finance/forecast.ts';

defineProps<{
    loading: boolean;
    title?: string;
    showTitle: boolean;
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

<style>
.safe-to-spend-widget .safe-to-spend-widget__title {
    margin-bottom: 2px;
    font-size: 13px;
    opacity: 0.7;
}

.safe-to-spend-widget .safe-to-spend-widget__amount {
    font-size: 30px;
    font-weight: 700;
    line-height: 1.15;
    font-variant-numeric: tabular-nums;
}

.safe-to-spend-widget .safe-to-spend-widget__negative {
    color: #c62a2f;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__negative {
    color: #ff6369;
}

.safe-to-spend-widget .safe-to-spend-widget__per-day {
    font-size: 13px;
    opacity: 0.7;
}

.safe-to-spend-widget .safe-to-spend-widget__bar {
    display: flex;
    overflow: hidden;
    height: 6px;
    margin: 12px 0 10px;
    border-radius: 3px;
    background: rgba(128, 128, 150, 0.2);
}

.safe-to-spend-widget .safe-to-spend-widget__segment {
    display: block;
    height: 100%;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-safe {
    background: #0b7a8f;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__bg-safe {
    background: #4cc3d9;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-bills {
    background: #f2b134;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-statements {
    background: #3d5a6c;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__bg-statements {
    background: #4a6578;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-installments {
    background: #085d6e;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__bg-installments {
    background: #38aec4;
}

.safe-to-spend-widget .safe-to-spend-widget__line {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-block: 2px;
    font-size: 13px;
    font-variant-numeric: tabular-nums;
}

.safe-to-spend-widget .safe-to-spend-widget__label {
    flex: 1 1 auto;
}

.safe-to-spend-widget .safe-to-spend-widget__dot {
    flex: 0 0 auto;
    width: 8px;
    height: 8px;
    border-radius: 50%;
}

.safe-to-spend-widget .safe-to-spend-widget__note {
    margin-top: 4px;
    font-size: 11px;
    opacity: 0.6;
}
</style>
