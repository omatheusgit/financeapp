// Pure helpers for the "Dica do dia" widget. The rules live in pkg/finance/insights; these only
// choose the greeting, the icons, the theme colors and the locale key of each tip.

import { MASCOT_IMAGE_PATH } from '@/consts/asset.ts';
import type { DailyInsight, InsightKind, InsightMood, InsightSeverity, MoodReason } from '@/models/finance_insights.ts';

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

export function getMoodTextKey(mood: InsightMood): string {
    const keys: Record<InsightMood, string> = {
        great: 'insights.moodGreat',
        good: 'insights.moodGood',
        neutral: 'insights.moodNeutral',
        worried: 'insights.moodWorried'
    };

    return keys[mood];
}

const REASON_TEXT_KEYS: Record<MoodReason['kind'], string> = {
    safe_negative: 'insights.reasonSafeNegative',
    overdue_bills: 'insights.reasonOverdueBills',
    goal_overdue: 'insights.reasonGoalOverdue',
    limits_over: 'insights.reasonLimitsOver',
    limits_near: 'insights.reasonLimitsNear',
    goal_behind: 'insights.reasonGoalBehind',
    goal_reached: 'insights.reasonGoalReached'
};

// Bills and limits have their own text for one and for many.
export function getReasonTextKey(reason: MoodReason): string {
    const key = REASON_TEXT_KEYS[reason.kind];
    const countable = reason.kind === 'overdue_bills' || reason.kind === 'limits_over';

    return countable && reason.count === 1 ? `${key}One` : key;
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
    savings_iof_soon: 'insights.savingsIofSoon',
    subscription_price_up: 'insights.subscriptionPriceUp',
    limit_pace: 'insights.limitPace',
    weekday_spend: 'insights.weekdaySpend'
};

// Returns the locale key and the values for the text of a tip. `monthlyNeeded`, `amount` and `previous` come in centavos
// and are formatted by the caller (it knows the currency).
export function getInsightText(insight: DailyInsight, formatCents: (cents: number) => string): { key: string, values: Record<string, string | number> } {
    const values: Record<string, string | number> = { ...insight.params };

    for (const name of ['monthlyNeeded', 'amount', 'previous']) {
        const value = insight.params[name];

        if (typeof value === 'number') {
            values[name] = formatCents(value);
        }
    }

    let key = INSIGHT_TEXT_KEYS[insight.kind] ?? 'insights.allGood';

    // Each weekday has its own sentence, since languages do not build it the same way.
    if (insight.kind === 'weekday_spend') {
        key += String(insight.params['weekday']);
    }

    return { key, values };
}

// The character follows the mood of the day; before it is known, it stays calm.
export function getMascotImage(mood: InsightMood | undefined): string {
    switch (mood) {
        case 'worried':
            return `${MASCOT_IMAGE_PATH}/worried.svg`;
        case 'great':
            return `${MASCOT_IMAGE_PATH}/celebrating.svg`;
        default:
            return `${MASCOT_IMAGE_PATH}/happy.svg`;
    }
}
