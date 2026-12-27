<template>
    <div class="home-strip" role="status" v-if="daily">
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

import type { DailyInsightsResponse, MissingEntry } from '@/models/finance_insights.ts';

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
</script>

<style>
.home-strip {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin: 4px 16px 12px;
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
