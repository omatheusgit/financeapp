<template>
    <v-card class="overview-widget daily-insights-widget h-100" :class="{ disabled: loading }">
        <v-card-text class="daily-insights-widget__body">
            <template v-if="daily">
                <div class="daily-insights-widget__hello">
                    <v-icon :icon="getMoodIcon(daily.mood)" :color="getMoodColor(daily.mood)" size="36" />
                    <div class="daily-insights-widget__hello-text">
                        <div class="text-title-medium">{{ greeting }}</div>
                        <div class="text-caption text-medium-emphasis">{{ title || tt('Daily tip') }}</div>
                    </div>
                </div>

                <ul class="daily-insights-widget__list" v-if="daily.insights.length">
                    <li class="daily-insights-widget__item" :key="insight.id" v-for="insight in daily.insights">
                        <v-icon :icon="getInsightIcon(insight.severity)" :color="getInsightColor(insight.severity)" size="18" />
                        <span class="daily-insights-widget__text" :title="insightText(insight)">{{ insightText(insight) }}</span>
                    </li>
                </ul>
                <div class="daily-insights-widget__list text-medium-emphasis" v-else>{{ tt('insights.allGood') }}</div>
            </template>

            <div class="daily-insights-widget__hello text-medium-emphasis" v-else-if="!loading && loadFailed">
                <v-icon :icon="mdiEmoticonNeutralOutline" size="36" />
                <span>{{ tt('insights.loadFailed') }}</span>
            </div>

            <v-skeleton-loader class="skeleton-no-margin flex-grow-1" type="text" :loading="true" v-else />
        </v-card-text>
    </v-card>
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
import { getGreetingKey, getInsightColor, getInsightText, getMoodColor } from '@/lib/finance/insights.ts';
import { mdiAlertOutline, mdiCheckCircleOutline, mdiEmoticonExcitedOutline, mdiEmoticonHappyOutline, mdiEmoticonNeutralOutline, mdiEmoticonSadOutline, mdiInformationOutline } from '@mdi/js';


defineProps<{
    loading: boolean;
    editing?: boolean;
    title?: string;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const insightsStore = useFinanceInsightsStore();

const daily = computed<DailyInsightsResponse | null>(() => insightsStore.daily);
const loadFailed = computed<boolean>(() => insightsStore.loadFailed);
const greeting = computed<string>(() => tt(getGreetingKey(new Date().getHours())));

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

function insightText(insight: DailyInsight): string {
    const text = getInsightText(insight, formatCents);
    return tt(text.key, text.values);
}

// Icons live here (not in src/lib or a shared file): a shared module that imports @mdi/js creates a chunk cycle that blanks the production build.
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

<style scoped>
.daily-insights-widget__body {
    display: flex;
    align-items: center;
    gap: 24px;
    height: 100%;
    overflow: hidden;
}

.daily-insights-widget__hello {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: 12px;
}

.daily-insights-widget__list {
    display: flex;
    flex: 1 1 auto;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    margin: 0;
    padding: 0;
    list-style: none;
    font-size: 0.875rem;
}

.daily-insights-widget__item {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
}

.daily-insights-widget__text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
