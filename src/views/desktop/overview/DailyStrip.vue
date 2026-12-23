<template>
    <div class="daily-strip">
        <template v-if="daily">
            <v-icon class="daily-strip__face" :icon="getMoodIcon(daily.mood)" :color="getMoodColor(daily.mood)" size="28" />
            <span class="daily-strip__mood" :class="`text-${getMoodColor(daily.mood)}`">{{ moodText }}</span>
            <template v-if="sentence">
                <v-divider class="daily-strip__divider" vertical />
                <span class="daily-strip__tip" :title="sentence">{{ sentence }}</span>
                <v-btn class="daily-strip__done" density="compact" variant="text" color="primary"
                       @click="dismissMissing" v-if="missing">{{ tt('Already recorded') }}</v-btn>
            </template>
        </template>
        <v-spacer />
        <v-btn class="customize-home-button" color="primary" variant="tonal" rounded="pill"
               :prepend-icon="mdiTuneVariant" :aria-label="tt('Customize')" to="/overview/edit">
            {{ tt('Customize') }}
        </v-btn>
        <v-btn class="add-expense-fab" color="primary" variant="flat" rounded="pill"
               :prepend-icon="mdiPlus" :aria-label="tt('Add Expense')" @click="emit('add-expense')">
            {{ tt('Add Expense') }}
        </v-btn>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { DailyInsightsResponse, InsightMood, MissingEntry } from '@/models/finance_insights.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getInsightText, getMoodColor, getMoodTextKey, getReasonTextKey } from '@/lib/finance/insights.ts';

// Icons live here (not in src/lib or a shared file): a shared module that imports @mdi/js creates a chunk cycle that blanks the production build.
import {
    mdiEmoticonExcitedOutline,
    mdiEmoticonHappyOutline,
    mdiEmoticonNeutralOutline,
    mdiEmoticonSadOutline,
    mdiPlus,
    mdiTuneVariant
} from '@mdi/js';

const emit = defineEmits<{
    (e: 'add-expense'): void;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const insightsStore = useFinanceInsightsStore();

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

// One sentence a day.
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

function formatCents(cents: number): string {
    const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
    return formatAmountToLocalizedNumeralsWithCurrency(amount, userStore.currentUserDefaultCurrency);
}

function getMoodIcon(mood: InsightMood): string {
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
</script>

<style scoped>
.daily-strip {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 40px;
    min-width: 0;
    margin-block-end: 16px;
}

.daily-strip__mood {
    flex: 0 0 auto;
    font-weight: 600;
}

.daily-strip__divider {
    flex: 0 0 auto;
    height: 20px;
    align-self: center;
}

.daily-strip__tip {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.daily-strip__done {
    margin-inline-start: -4px;
}

.daily-strip .v-btn {
    flex: 0 0 auto;
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
}
</style>
