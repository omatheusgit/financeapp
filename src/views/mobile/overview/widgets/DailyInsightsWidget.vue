<template>
    <f7-card class="daily-insights-widget no-margin-top margin-bottom" :class="{ 'skeleton-text': loading && !daily }">
        <f7-card-content>
            <div class="daily-insights-widget__title" v-if="showTitle">{{ title || tt('Daily tip') }}</div>

            <template v-if="daily">
                <div class="daily-insights-widget__hello">
                    <svg class="daily-insights-widget__mood" :class="colorClass(getMoodColor(daily.mood))" viewBox="0 0 24 24" aria-hidden="true">
                        <path :d="getMoodIcon(daily.mood)" fill="currentColor" />
                    </svg>
                    <span class="daily-insights-widget__greeting">{{ tt('Daily tip') }}</span>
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
                <div class="daily-insights-widget__hello"><span class="daily-insights-widget__greeting">{{ tt('Daily tip') }}</span></div>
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

import type { DailyInsight, DailyInsightsResponse, InsightMood, InsightSeverity } from '@/models/finance_insights.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getInsightColor, getInsightText, getMoodColor } from '@/lib/finance/insights.ts';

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

// Palette-aligned text color classes for each Vuetify color name used by the helpers.
const COLOR_CLASSES: Record<string, string> = {
    success: 'text-income',
    error: 'text-expense',
    warning: 'daily-insights-widget__color-amber',
    info: 'text-color-theme',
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

// Raw @mdi/js paths: the mobile bundle must not import @mdi/js (it lives in the desktop vendor chunk), and a shared module that does creates a chunk cycle.
const mdiAlertOutline = 'M12,2L1,21H23M12,6L19.53,19H4.47M11,10V14H13V10M11,16V18H13V16'; // @mdi/js
const mdiCheckCircleOutline = 'M12 2C6.5 2 2 6.5 2 12S6.5 22 12 22 22 17.5 22 12 17.5 2 12 2M12 20C7.59 20 4 16.41 4 12S7.59 4 12 4 20 7.59 20 12 16.41 20 12 20M16.59 7.58L10 14.17L7.41 11.59L6 13L10 17L18 9L16.59 7.58Z'; // @mdi/js
const mdiEmoticonExcitedOutline = 'M12,2C6.47,2 2,6.47 2,12C2,17.53 6.47,22 12,22A10,10 0 0,0 22,12C22,6.47 17.5,2 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20M13,9.94L14.06,11L15.12,9.94L16.18,11L17.24,9.94L15.12,7.82L13,9.94M8.88,9.94L9.94,11L11,9.94L8.88,7.82L6.76,9.94L7.82,11L8.88,9.94M12,17.5C14.33,17.5 16.31,16.04 17.11,14H6.89C7.69,16.04 9.67,17.5 12,17.5Z'; // @mdi/js
const mdiEmoticonHappyOutline = 'M20,12A8,8 0 0,0 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12M22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2A10,10 0 0,1 22,12M10,9.5C10,10.3 9.3,11 8.5,11C7.7,11 7,10.3 7,9.5C7,8.7 7.7,8 8.5,8C9.3,8 10,8.7 10,9.5M17,9.5C17,10.3 16.3,11 15.5,11C14.7,11 14,10.3 14,9.5C14,8.7 14.7,8 15.5,8C16.3,8 17,8.7 17,9.5M12,17.23C10.25,17.23 8.71,16.5 7.81,15.42L9.23,14C9.68,14.72 10.75,15.23 12,15.23C13.25,15.23 14.32,14.72 14.77,14L16.19,15.42C15.29,16.5 13.75,17.23 12,17.23Z'; // @mdi/js
const mdiEmoticonNeutralOutline = 'M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20M8.5,11A1.5,1.5 0 0,1 7,9.5A1.5,1.5 0 0,1 8.5,8A1.5,1.5 0 0,1 10,9.5A1.5,1.5 0 0,1 8.5,11M17,9.5A1.5,1.5 0 0,1 15.5,11A1.5,1.5 0 0,1 14,9.5A1.5,1.5 0 0,1 15.5,8A1.5,1.5 0 0,1 17,9.5M16,14V16H8V14H16Z'; // @mdi/js
const mdiEmoticonSadOutline = 'M20,12A8,8 0 0,0 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12M22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2A10,10 0 0,1 22,12M15.5,8C16.3,8 17,8.7 17,9.5C17,10.3 16.3,11 15.5,11C14.7,11 14,10.3 14,9.5C14,8.7 14.7,8 15.5,8M10,9.5C10,10.3 9.3,11 8.5,11C7.7,11 7,10.3 7,9.5C7,8.7 7.7,8 8.5,8C9.3,8 10,8.7 10,9.5M12,14C13.75,14 15.29,14.72 16.19,15.81L14.77,17.23C14.32,16.5 13.25,16 12,16C10.75,16 9.68,16.5 9.23,17.23L7.81,15.81C8.71,14.72 10.25,14 12,14Z'; // @mdi/js
const mdiInformationOutline = 'M11,9H13V7H11M12,20C7.59,20 4,16.41 4,12C4,7.59 7.59,4 12,4C16.41,4 20,7.59 20,12C20,16.41 16.41,20 12,20M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M11,17H13V11H11V17Z'; // @mdi/js

function getMoodIcon(mood: InsightMood | undefined): string {
    switch (mood) {
        case 'great':
            return mdiEmoticonExcitedOutline;
        case 'good':
            return mdiEmoticonHappyOutline;
        case 'worried':
            return mdiEmoticonSadOutline;
        default:
            return mdiEmoticonNeutralOutline;
    }
}

function getInsightIcon(severity: InsightSeverity): string {
    switch (severity) {
        case 'warning':
            return mdiAlertOutline;
        case 'positive':
            return mdiCheckCircleOutline;
        default:
            return mdiInformationOutline;
    }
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

.daily-insights-widget .daily-insights-widget__color-amber {
    color: #b45309;
}

.dark .daily-insights-widget .daily-insights-widget__color-amber {
    color: #f2b134;
}
</style>
