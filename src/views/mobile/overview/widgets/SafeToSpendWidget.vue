<template>
    <overview-block class="safe-to-spend-widget" data-tour="safe-to-spend" :title="title || tt('Safe to spend')" :loading="loading && !forecast">
            <template v-if="forecast">
                <div class="safe-to-spend-widget__amount" :class="{ 'text-expense': forecast.safeToSpend < 0 }">
                    {{ formatCents(shownAmount) }}
                </div>
                <div class="safe-to-spend-widget__per-day">
                    <template v-if="forecast.perDay > 0">{{ tt('format.misc.safePerDay', { amount: formatCents(forecast.perDay) }) }}</template>
                    <template v-else-if="forecast.safeToSpend < 0">{{ tt('format.misc.safeShort', { amount: formatCents(-forecast.safeToSpend) }) }}</template>
                    <template v-else>{{ tt('Nothing left to spend this month') }}</template>
                </div>

                <div class="safe-to-spend-widget__bar" role="img" :aria-label="tt('Safe to spend')">
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-safe" :style="{ width: `${segments.safe}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-statements" :style="{ width: `${segments.card}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-bills" :style="{ width: `${segments.bills}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-save" :style="{ width: `${segments.save}%` }"></span>
                </div>

                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-safe"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Money to spend') }}</span>
                    <span>{{ formatCents(forecast.available) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-incoming"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Still to receive this month') }}</span>
                    <f7-link class="safe-to-spend-widget__action" href="/schedule/list"
                             v-if="!forecast.hasScheduledIncome && isUserScheduledTransactionEnabled()">{{ tt('Add salary') }}</f7-link>
                    <span v-else>{{ formatCents(forecast.incoming) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-statements"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Already on the cards') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.cardDebt) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-bills"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Bills until the end of the month') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.unpaidBills + forecast.unpaidInstallments) }}</span>
                </div>
                <div class="safe-to-spend-widget__line" v-if="forecast.reservedForGoals">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-save"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('Reserved for goals') }}</span>
                    <span class="text-expense">{{ formatCents(forecast.reservedForGoals) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-save"></span>
                    <span class="safe-to-spend-widget__label">{{ tt('To save this month') }}</span>
                    <f7-link class="safe-to-spend-widget__action safe-to-spend-widget__edit" @click="editTarget">
                        <template v-if="forecast.savingTarget || forecast.toSave">{{ formatCents(forecast.toSave) }}</template>
                        <template v-else>{{ tt('Set amount') }}</template>
                        <f7-icon f7="pencil" size="14" />
                    </f7-link>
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
    </overview-block>
</template>

<script setup lang="ts">
import OverviewBlock from './OverviewBlock.vue';

import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { useCountUp } from '@/lib/count_up.ts';
import { getSafeToSpendSegments, type SafeToSpendSegments } from '@/lib/finance/forecast.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { isUserScheduledTransactionEnabled } from '@/lib/server_settings.ts';

defineProps<{
    loading: boolean;
    title?: string;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const { showPrompt, showToast } = useI18nUIComponents();

const settingsStore = useSettingsStore();
const safeToSpendStore = useFinanceSafeToSpendStore();

const forecast = computed<SafeToSpendResponse | null>(() => safeToSpendStore.forecast);
const loadFailed = computed<boolean>(() => safeToSpendStore.loadFailed);
const shownAmount = useCountUp(() => forecast.value?.safeToSpend ?? null,
    () => safeToSpendStore.lastShownAmount, value => safeToSpendStore.lastShownAmount = value);
const segments = computed<SafeToSpendSegments>(() => forecast.value ? getSafeToSpendSegments(forecast.value) : { safe: 0, card: 0, bills: 0, save: 0 });

function editTarget(): void {
    const current = forecast.value?.savingTarget ?? 0;
    const text = current ? (current / 100).toFixed(2).replace('.', ',') : '';

    showPrompt('How much do you want to save every month?', text, value => {
        const amount = value.trim() ? parseAmountTextToCents(value) : 0;

        if (amount === null) {
            showToast('Unable to save the amount');
            return;
        }

        safeToSpendStore.saveSavingTarget(amount).catch(error => showToast(error?.message ?? 'Unable to save the amount'));
    });
}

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
    color: var(--ebk-dark-expense);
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
    background: #2f4cc0;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__bg-safe {
    background: var(--ebk-dark-brand);
}

.safe-to-spend-widget .safe-to-spend-widget__bg-bills {
    background: #f2b134;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-incoming {
    background: #2e9e5b;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-save {
    background: #7c5cd6;
}

.safe-to-spend-widget .safe-to-spend-widget__action {
    gap: 4px;
    font-size: 13px;
}

.safe-to-spend-widget .safe-to-spend-widget__bg-statements {
    background: #27306b;
}

.dark .safe-to-spend-widget .safe-to-spend-widget__bg-statements {
    background: var(--ebk-dark-slate);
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

/* The parts of the bar fill one after the other. */
:root:not(.ebk-still) .page:not([data-ebk-left]) .safe-to-spend-widget .safe-to-spend-widget__segment:nth-child(2) {
    animation-delay: 60ms;
}

:root:not(.ebk-still) .page:not([data-ebk-left]) .safe-to-spend-widget .safe-to-spend-widget__segment:nth-child(3) {
    animation-delay: 120ms;
}

:root:not(.ebk-still) .page:not([data-ebk-left]) .safe-to-spend-widget .safe-to-spend-widget__segment:nth-child(4) {
    animation-delay: 180ms;
}
</style>
