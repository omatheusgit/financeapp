<template>
    <div class="daily-strip">
        <template v-if="daily">
            <v-icon class="daily-strip__face" :icon="getMoodIcon(daily.mood)" :color="getMoodColor(daily.mood)" size="28" />
            <span class="daily-strip__mood" :class="`text-${getMoodColor(daily.mood)}`">{{ moodText }}</span>
            <template v-if="tip">
                <v-divider class="daily-strip__divider" vertical />
                <span class="daily-strip__tip" :title="tip">{{ tip }}</span>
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
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import type { DailyInsightsResponse, InsightMood } from '@/models/finance_insights.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { getInsightText, getMoodColor, getMoodTextKey } from '@/lib/finance/insights.ts';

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

const daily = computed<DailyInsightsResponse | null>(() => insightsStore.daily);
const moodText = computed<string>(() => daily.value ? tt(getMoodTextKey(daily.value.mood)) : '');

// One sentence a day: the first tip, which the server sends by importance.
const tip = computed<string>(() => {
    const insight = daily.value?.insights[0];

    if (!insight) {
        return '';
    }

    const text = getInsightText(insight, formatCents);
    return tt(text.key, text.values);
});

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

.daily-strip .v-btn {
    flex: 0 0 auto;
    font-weight: 600;
    letter-spacing: 0;
    text-transform: none;
}
</style>
