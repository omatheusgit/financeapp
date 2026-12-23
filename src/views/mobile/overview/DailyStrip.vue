<template>
    <div class="home-strip" role="status" v-if="daily">
        <svg class="home-strip-face" :class="`home-strip-${daily.mood}`" viewBox="0 0 24 24" aria-hidden="true">
            <path :d="getMoodIcon(daily.mood)" fill="currentColor" />
        </svg>
        <div class="home-strip-text">
            <div class="home-strip-mood">{{ moodText }}</div>
            <div class="home-strip-tip" v-if="sentence">{{ sentence }}</div>
            <a href="#" class="home-strip-done" @click.prevent="dismissMissing" v-if="missing">{{ tt('Already recorded') }}</a>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useHomeAmount } from './widgets/useHomeAmount.ts';

import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import type { DailyInsightsResponse, InsightMood, MissingEntry } from '@/models/finance_insights.ts';

import { getInsightText, getMoodTextKey, getReasonTextKey } from '@/lib/finance/insights.ts';

const { tt } = useI18n();
const { formatCents } = useHomeAmount();

const insightsStore = useFinanceInsightsStore();

// the same key as the desktop strip
const DISMISSED_KEY = 'finance_dismissed_missing_entry';

const dismissedId = ref<string>(localStorage.getItem(DISMISSED_KEY) ?? '');

const daily = computed<DailyInsightsResponse | null>(() => insightsStore.daily);

const moodText = computed<string>(() => {
    if (!daily.value) {
        return '';
    }

    const mood = tt(getMoodTextKey(daily.value.mood));
    const reason = daily.value.reason;

    return reason ? `${mood}: ${tt(getReasonTextKey(reason), { count: reason.count })}` : mood;
});

// An entry that may be missing comes before the tip, until the person says it is recorded.
const missing = computed<MissingEntry | null>(() => {
    const entry = daily.value?.missing;
    return entry && entry.id !== dismissedId.value ? entry : null;
});

const sentence = computed<string>(() => {
    if (missing.value) {
        return missing.value.kind === 'recurring'
            ? tt('format.misc.missingRecurring', { name: missing.value.name, day: missing.value.day })
            : tt('format.misc.missingEntries', { days: missing.value.day });
    }

    const insight = daily.value?.tip;

    if (!insight) {
        return '';
    }

    const text = getInsightText(insight, formatCents);
    return tt(text.key, text.values);
});

function dismissMissing(): void {
    dismissedId.value = missing.value?.id ?? '';
    localStorage.setItem(DISMISSED_KEY, dismissedId.value);
}

// Raw @mdi/js paths: the mobile bundle must not import @mdi/js (it lives in the desktop vendor chunk).
const MOOD_ICONS: Record<InsightMood, string> = {
    great: 'M12,2C6.47,2 2,6.47 2,12C2,17.53 6.47,22 12,22A10,10 0 0,0 22,12C22,6.47 17.5,2 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20M13,9.94L14.06,11L15.12,9.94L16.18,11L17.24,9.94L15.12,7.82L13,9.94M8.88,9.94L9.94,11L11,9.94L8.88,7.82L6.76,9.94L7.82,11L8.88,9.94M12,17.5C14.33,17.5 16.31,16.04 17.11,14H6.89C7.69,16.04 9.67,17.5 12,17.5Z',
    good: 'M20,12A8,8 0 0,0 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12M22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2A10,10 0 0,1 22,12M10,9.5C10,10.3 9.3,11 8.5,11C7.7,11 7,10.3 7,9.5C7,8.7 7.7,8 8.5,8C9.3,8 10,8.7 10,9.5M17,9.5C17,10.3 16.3,11 15.5,11C14.7,11 14,10.3 14,9.5C14,8.7 14.7,8 15.5,8C16.3,8 17,8.7 17,9.5M12,17.23C10.25,17.23 8.71,16.5 7.81,15.42L9.23,14C9.68,14.72 10.75,15.23 12,15.23C13.25,15.23 14.32,14.72 14.77,14L16.19,15.42C15.29,16.5 13.75,17.23 12,17.23Z',
    neutral: 'M12,2A10,10 0 0,0 2,12A10,10 0 0,0 12,22A10,10 0 0,0 22,12A10,10 0 0,0 12,2M12,20A8,8 0 0,1 4,12A8,8 0 0,1 12,4A8,8 0 0,1 20,12A8,8 0 0,1 12,20M8.5,11A1.5,1.5 0 0,1 7,9.5A1.5,1.5 0 0,1 8.5,8A1.5,1.5 0 0,1 10,9.5A1.5,1.5 0 0,1 8.5,11M17,9.5A1.5,1.5 0 0,1 15.5,11A1.5,1.5 0 0,1 14,9.5A1.5,1.5 0 0,1 15.5,8A1.5,1.5 0 0,1 17,9.5M16,14V16H8V14H16Z',
    worried: 'M20,12A8,8 0 0,0 12,4A8,8 0 0,0 4,12A8,8 0 0,0 12,20A8,8 0 0,0 20,12M22,12A10,10 0 0,1 12,22A10,10 0 0,1 2,12A10,10 0 0,1 12,2A10,10 0 0,1 22,12M15.5,8C16.3,8 17,8.7 17,9.5C17,10.3 16.3,11 15.5,11C14.7,11 14,10.3 14,9.5C14,8.7 14.7,8 15.5,8M10,9.5C10,10.3 9.3,11 8.5,11C7.7,11 7,10.3 7,9.5C7,8.7 7.7,8 8.5,8C9.3,8 10,8.7 10,9.5M12,14C13.75,14 15.29,14.72 16.19,15.81L14.77,17.23C14.32,16.5 13.25,16 12,16C10.75,16 9.68,16.5 9.23,17.23L7.81,15.81C8.71,14.72 10.25,14 12,14Z'
};

function getMoodIcon(mood: InsightMood): string {
    return MOOD_ICONS[mood] ?? MOOD_ICONS.neutral;
}
</script>

<style>
.home-strip {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin: 4px 16px 12px;
}

.home-strip-face {
    flex: 0 0 auto;
    width: 32px;
    height: 32px;
    color: var(--f7-theme-color);
}

.home-strip-great,
.home-strip-good {
    color: var(--f7-color-green);
}

.home-strip-worried {
    color: var(--f7-color-red);
}

.home-strip-mood {
    font-weight: 700;
}

.home-strip-tip {
    font-size: 14px;
    color: var(--f7-list-item-footer-text-color);
}

.home-strip-done {
    display: inline-block;
    min-height: 32px;
    padding-top: 6px;
    font-size: 14px;
    font-weight: 600;
}
</style>
