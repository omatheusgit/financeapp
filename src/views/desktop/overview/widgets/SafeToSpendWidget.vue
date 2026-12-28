<template>
    <v-card class="overview-widget safe-to-spend-widget h-100" data-tour="safe-to-spend" :class="{ disabled: loading }">
        <template #title>
            <overview-widget-header :title="title || tt('Safe to spend')" :icon="mdiWalletOutline" />
        </template>

        <v-card-text class="overview-widget__body safe-to-spend-widget__body">
            <template v-if="forecast">
                <div class="safe-to-spend-widget__amount overview-widget__amount" :class="{ 'text-expense': forecast.safeToSpend < 0 }">
                    {{ formatCents(shownAmount) }}
                </div>
                <div class="safe-to-spend-widget__per-day text-medium-emphasis">
                    <template v-if="forecast.perDay > 0">{{ tt('format.misc.safePerDay', { amount: formatCents(forecast.perDay) }) }}</template>
                    <template v-else-if="forecast.safeToSpend < 0">{{ tt('format.misc.safeShort', { amount: formatCents(-forecast.safeToSpend) }) }}</template>
                    <template v-else>{{ tt('Nothing left to spend this month') }}</template>
                </div>

                <div class="safe-to-spend-widget__bar" role="img" :aria-label="tt('Safe to spend')">
                    <span class="safe-to-spend-widget__segment bg-primary" :style="{ width: `${segments.safe}%` }"></span>
                    <span class="safe-to-spend-widget__segment bg-secondary" :style="{ width: `${segments.card}%` }"></span>
                    <span class="safe-to-spend-widget__segment bg-warning" :style="{ width: `${segments.bills}%` }"></span>
                    <span class="safe-to-spend-widget__segment safe-to-spend-widget__bg-save" :style="{ width: `${segments.save}%` }"></span>
                </div>

                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-primary"></span>
                    <span class="flex-grow-1">{{ tt('Money to spend') }}</span>
                    <span class="overview-widget__amount">{{ formatCents(forecast.available) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-success"></span>
                    <span class="flex-grow-1">{{ tt('Still to receive this month') }}</span>
                    <router-link class="safe-to-spend-widget__action" to="/schedule/list"
                                 v-if="!forecast.hasScheduledIncome && isUserScheduledTransactionEnabled()">{{ tt('Add salary') }}</router-link>
                    <span class="overview-widget__amount" v-else>{{ formatCents(forecast.incoming) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-secondary"></span>
                    <span class="flex-grow-1">{{ tt('Already on the cards') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.cardDebt) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot bg-warning"></span>
                    <span class="flex-grow-1">{{ tt('Bills until the end of the month') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.unpaidBills + forecast.unpaidInstallments) }}</span>
                </div>
                <div class="safe-to-spend-widget__line" v-if="forecast.reservedForGoals">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-save"></span>
                    <span class="flex-grow-1">{{ tt('Reserved for goals') }}</span>
                    <span class="overview-widget__amount text-expense">{{ formatCents(forecast.reservedForGoals) }}</span>
                </div>
                <div class="safe-to-spend-widget__line">
                    <span class="safe-to-spend-widget__dot safe-to-spend-widget__bg-save"></span>
                    <span class="flex-grow-1">{{ tt('To save this month') }}</span>
                    <button type="button" class="safe-to-spend-widget__action" :disabled="editing"
                            :aria-label="tt('Change the amount to save every month')" @click="openTarget">
                        <span class="overview-widget__amount" v-if="forecast.savingTarget || forecast.toSave">{{ formatCents(forecast.toSave) }}</span>
                        <span v-else>{{ tt('Set amount') }}</span>
                        <v-icon class="ms-1" :icon="mdiPencilOutline" size="14" />
                    </button>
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

        <v-dialog width="420" v-model="targetOpen">
            <v-card :title="tt('How much do you want to save every month?')">
                <v-card-text>
                    <amount-input :label="tt('Amount to save every month')" :currency="forecast?.currency ?? ''" :show-currency="true"
                                  :persistent-placeholder="true" v-model="target" />
                    <div class="text-caption text-medium-emphasis mt-2">{{ tt('What you already moved to savings this month is taken off. Use 0 to remove it.') }}</div>
                    <v-alert class="mt-3" type="error" variant="tonal" density="compact" v-if="targetError">{{ tt(targetError) }}</v-alert>
                </v-card-text>
                <v-card-actions>
                    <v-spacer />
                    <v-btn variant="text" @click="targetOpen = false">{{ tt('Cancel') }}</v-btn>
                    <v-btn data-enter-submit color="primary" :loading="saving" @click="saveTarget">{{ tt('Save') }}</v-btn>
                </v-card-actions>
            </v-card>
        </v-dialog>
    </v-card>
</template>

<script setup lang="ts">
import OverviewWidgetHeader from './OverviewWidgetHeader.vue';

import { computed, ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useFinanceSafeToSpendStore } from '@/stores/financeSafeToSpend.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getSafeToSpendSegments, type SafeToSpendSegments } from '@/lib/finance/forecast.ts';

import { isUserScheduledTransactionEnabled } from '@/lib/server_settings.ts';

import { mdiWalletOutline, mdiPencilOutline } from '@mdi/js';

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
const shownAmount = computed<number>(() => forecast.value?.safeToSpend ?? 0);
const segments = computed<SafeToSpendSegments>(() => forecast.value ? getSafeToSpendSegments(forecast.value) : { safe: 0, card: 0, bills: 0, save: 0 });

const targetOpen = ref<boolean>(false);
const target = ref<number>(0);
const targetError = ref<string>('');
const saving = ref<boolean>(false);

function openTarget(): void {
    target.value = forecast.value?.savingTarget ?? 0;
    targetError.value = '';
    targetOpen.value = true;
}

function saveTarget(): void {
    saving.value = true;
    targetError.value = '';

    safeToSpendStore.saveSavingTarget(Math.max(0, Number(target.value))).then(() => {
        targetOpen.value = false;
    }).catch(error => {
        targetError.value = error?.message ?? 'Unable to save the amount';
    }).finally(() => {
        saving.value = false;
    });
}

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

/* The parts of the bar fill one after the other. */
.safe-to-spend-widget__segment:nth-child(2) {
    animation-delay: 60ms;
}

.safe-to-spend-widget__segment:nth-child(3) {
    animation-delay: 120ms;
}

.safe-to-spend-widget__segment:nth-child(4) {
    animation-delay: 180ms;
}

.safe-to-spend-widget__bg-save {
    background: #7c5cd6;
}

.safe-to-spend-widget__action {
    padding: 0;
    border: 0;
    background: none;
    color: rgb(var(--v-theme-primary));
    font: inherit;
    text-decoration: none;
    cursor: pointer;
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
