// Pure helpers for the "Dica do dia" widget. The rules live in pkg/finance/insights; these only
// choose the greeting, the icons, the theme colors and the locale key of each tip.

import type { DailyInsight, InsightKind, InsightMood, InsightSeverity } from '@/models/finance_insights.ts';

import {
    mdiAlertOutline,
    mdiCheckCircleOutline,
    mdiEmoticonExcitedOutline,
    mdiEmoticonHappyOutline,
    mdiEmoticonNeutralOutline,
    mdiEmoticonSadOutline,
    mdiInformationOutline
} from '@mdi/js';

// Morning from 05:00, afternoon from 12:00, evening from 18:00 until 04:59.
export function getGreetingKey(hour: number): string {
    if (hour >= 5 && hour < 12) {
        return 'insights.greetingMorning';
    }

    if (hour >= 12 && hour < 18) {
        return 'insights.greetingAfternoon';
    }

    return 'insights.greetingEvening';
}

export function getMoodIcon(mood: InsightMood | undefined): string {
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

// Vuetify theme color names only, never fixed hex values, so the palette can change.
export function getMoodColor(mood: InsightMood | undefined): string {
    switch (mood) {
        case 'great':
        case 'good':
            return 'success';
        case 'worried':
            return 'error';
        default:
            return 'primary';
    }
}

export function getInsightIcon(severity: InsightSeverity): string {
    switch (severity) {
        case 'warning':
            return mdiAlertOutline;
        case 'positive':
            return mdiCheckCircleOutline;
        default:
            return mdiInformationOutline;
    }
}

export function getInsightColor(severity: InsightSeverity): string {
    switch (severity) {
        case 'warning':
            return 'warning';
        case 'positive':
            return 'success';
        default:
            return 'info';
    }
}

const INSIGHT_TEXT_KEYS: Record<InsightKind, string> = {
    goal_no_deposits: 'insights.goalNoDeposits',
    goal_off_track: 'insights.goalOffTrack',
    goal_overdue: 'insights.goalOverdue',
    goal_reached: 'insights.goalReached',
    goals_stale: 'insights.goalsStale',
    limit_near: 'insights.limitNear',
    limit_over: 'insights.limitOver',
    no_entries_days: 'insights.noEntriesDays'
};

// Returns the locale key and the values for the text of a tip. `monthlyNeeded` comes in centavos
// and is formatted by the caller (it knows the currency).
export function getInsightText(insight: DailyInsight, formatCents: (cents: number) => string): { key: string, values: Record<string, string | number> } {
    const values: Record<string, string | number> = { ...insight.params };

    if (typeof insight.params['monthlyNeeded'] === 'number') {
        values['monthlyNeeded'] = formatCents(insight.params['monthlyNeeded']);
    }

    return { key: INSIGHT_TEXT_KEYS[insight.kind] ?? 'insights.allGood', values };
}
