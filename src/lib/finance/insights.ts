// Pure helpers for the "Dica do dia" widget. The rules live in pkg/finance/insights; these only
// choose the greeting, the icons, the theme colors and the locale key of each tip.

import type { DailyInsight, InsightKind, InsightMood, InsightSeverity } from '@/models/finance_insights.ts';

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

// CSS classes of the home page background tint for the mood (see HomePage styles).
export function getMoodTintClass(mood: InsightMood | undefined): string {
    return `home-mood home-mood--${mood ?? 'neutral'}`;
}

// Vuetify theme color names only, never fixed hex values, so the palette can change.
export function getMoodColor(mood: InsightMood | undefined): string {
    switch (mood) {
        case 'great':
        case 'good':
            return 'success';
        case 'worried':
            // Red is reserved for money going out (docs/design/paleta.md), so worry is amber.
            return 'warning';
        default:
            return 'primary';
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
    no_entries_days: 'insights.noEntriesDays',
    savings_check_stale: 'insights.savingsCheckStale',
    savings_iof_soon: 'insights.savingsIofSoon'
};

// Returns the locale key and the values for the text of a tip. `monthlyNeeded` and `amount` come in centavos
// and is formatted by the caller (it knows the currency).
export function getInsightText(insight: DailyInsight, formatCents: (cents: number) => string): { key: string, values: Record<string, string | number> } {
    const values: Record<string, string | number> = { ...insight.params };

    for (const name of ['monthlyNeeded', 'amount']) {
        const value = insight.params[name];

        if (typeof value === 'number') {
            values[name] = formatCents(value);
        }
    }

    return { key: INSIGHT_TEXT_KEYS[insight.kind] ?? 'insights.allGood', values };
}
