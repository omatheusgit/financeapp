<template>
    <f7-card class="daily-insights-widget no-margin-top margin-bottom" :class="{ 'skeleton-text': loading && !daily }">
        <f7-card-content>
            <div class="daily-insights-widget__title" v-if="showTitle">{{ title || tt('Daily tip') }}</div>

            <template v-if="daily">
                <div class="daily-insights-widget__hello">
                    <svg class="daily-insights-widget__mood" :class="colorClass(getMoodColor(daily.mood))" viewBox="0 0 24 24" aria-hidden="true">
                        <path :d="getMoodIcon(daily.mood)" fill="currentColor" />
                    </svg>
                    <span class="daily-insights-widget__greeting">{{ greeting }}</span>
                </div>

                <ul class="daily-insights-widget__list" v-if="daily.insights.length">
                    <li class="daily-insights-widget__item" :key="insight.id" v-for="insight in daily.insights">
                        <svg class="daily-insights-widget__icon" :class="colorClass(getInsightColor(insight.severity))" viewBox="0 0 24 24" aria-hidden="true">
                            <path :d="getInsightIcon(insight.severity)" fill="currentColor" />
                        </svg>
                        <span>{{ insightText(insight) }}</span>
                    </li>
                </ul>
                <div class="daily-insights-widget__empty" v-else>{{ tt('insights.allGood') }}</div>
            </template>

            <template v-else-if="loading">
                <div class="daily-insights-widget__hello"><span class="daily-insights-widget__greeting">Good morning</span></div>
                <div class="daily-insights-widget__empty">All good here</div>
            </template>

            <div class="daily-insights-widget__empty" v-else-if="loadFailed">{{ tt('insights.loadFailed') }}</div>
        </f7-card-content>
    </f7-card>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { DailyInsight, DailyInsightsResponse } from '@/models/finance_insights.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getGreetingKey, getInsightColor, getInsightIcon, getInsightText, getMoodColor, getMoodIcon } from '@/lib/finance/insights.ts';

defineProps<{
    loading: boolean;
    title?: string;
    showTitle: boolean;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const insightsStore = useFinanceInsightsStore();

const daily = computed<DailyInsightsResponse | null>(() => insightsStore.daily);
const loadFailed = computed<boolean>(() => insightsStore.loadFailed);
const greeting = computed<string>(() => tt(getGreetingKey(new Date().getHours())));

// Framework7 text color classes, which follow the app theme, for each Vuetify color name used by the helpers.
const COLOR_CLASSES: Record<string, string> = {
    success: 'text-color-green',
    error: 'text-color-red',
    warning: 'text-color-orange',
    info: 'text-color-blue',
    primary: 'text-color-theme'
};

function colorClass(color: string): string {
    return COLOR_CLASSES[color] ?? '';
}

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

function insightText(insight: DailyInsight): string {
    const text = getInsightText(insight, formatCents);
    return tt(text.key, text.values);
}
</script>

<style>
.daily-insights-widget .daily-insights-widget__title {
    margin-bottom: 2px;
    font-size: 13px;
    opacity: 0.7;
}

.daily-insights-widget .daily-insights-widget__hello {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 6px;
}

.daily-insights-widget .daily-insights-widget__mood {
    flex: 0 0 auto;
    width: 32px;
    height: 32px;
}

.daily-insights-widget .daily-insights-widget__greeting {
    font-size: 18px;
    font-weight: 600;
}

.daily-insights-widget .daily-insights-widget__list {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: 13px;
}

.daily-insights-widget .daily-insights-widget__item {
    display: flex;
    align-items: flex-start;
    gap: 8px;
}

.daily-insights-widget .daily-insights-widget__icon {
    flex: 0 0 auto;
    width: 18px;
    height: 18px;
    margin-top: 1px;
}

.daily-insights-widget .daily-insights-widget__empty {
    font-size: 13px;
    opacity: 0.7;
}
</style>
