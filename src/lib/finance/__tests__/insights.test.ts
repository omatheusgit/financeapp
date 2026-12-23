import { describe, expect, test } from 'vitest';

import type { DailyInsight } from '@/models/finance_insights.ts';

import { getGreetingKey, getInsightColor, getInsightText, getMoodColor } from '@/lib/finance/insights.ts';

describe('getGreetingKey', () => {
    test.each([
        [0, 'insights.greetingEvening'],
        [4, 'insights.greetingEvening'],
        [5, 'insights.greetingMorning'],
        [11, 'insights.greetingMorning'],
        [12, 'insights.greetingAfternoon'],
        [17, 'insights.greetingAfternoon'],
        [18, 'insights.greetingEvening'],
        [23, 'insights.greetingEvening']
    ])('hour %i', (hour, key) => {
        expect(getGreetingKey(hour)).toBe(key);
    });
});

describe('mood and severity', () => {
    test('colors are theme color names', () => {
        expect(getMoodColor('worried')).toBe('error');
        expect(getMoodColor('good')).toBe('success');
        expect(getInsightColor('warning')).toBe('warning');
        expect(getInsightColor('positive')).toBe('success');
        expect(getInsightColor('info')).toBe('info');
    });
});

describe('getInsightText', () => {
    const format = (cents: number): string => `R$ ${cents / 100}`;

    test('formats the monthly amount and keeps the other params', () => {
        const insight: DailyInsight = { id: 'goal_off_track:1', kind: 'goal_off_track', severity: 'warning', params: { goalName: 'Trip', monthlyNeeded: 50000 } };
        expect(getInsightText(insight, format)).toEqual({ key: 'insights.goalOffTrack', values: { goalName: 'Trip', monthlyNeeded: 'R$ 500' } });
    });

    test('formats the amount of a savings tip too', () => {
        const insight: DailyInsight = { id: 'savings_iof_soon:5', kind: 'savings_iof_soon', severity: 'info', params: { boxName: 'Reserva', days: 3, amount: 120000 } };
        expect(getInsightText(insight, format)).toEqual({ key: 'insights.savingsIofSoon', values: { boxName: 'Reserva', days: 3, amount: 'R$ 1200' } });
    });

    test('picks the sentence of the weekday and formats both prices', () => {
        const weekday: DailyInsight = { id: 'weekday_spend:5', kind: 'weekday_spend', severity: 'info', params: { weekday: 5 } };
        expect(getInsightText(weekday, format).key).toBe('insights.weekdaySpend5');

        const price: DailyInsight = { id: 'subscription_price_up:x', kind: 'subscription_price_up', severity: 'info', params: { name: 'Stream', previous: 4000, amount: 5000 } };
        expect(getInsightText(price, format).values).toEqual({ name: 'Stream', previous: 'R$ 40', amount: 'R$ 50' });
    });

    test('maps every kind to its own key', () => {
        const kinds = ['goal_no_deposits', 'goal_off_track', 'goal_overdue', 'goal_reached', 'goals_stale', 'limit_near', 'limit_over', 'no_entries_days', 'savings_check_stale', 'savings_iof_soon', 'subscription_price_up', 'limit_pace', 'weekday_spend'] as const;
        const keys = kinds.map(kind => getInsightText({ id: kind, kind, severity: 'info', params: {} }, format).key);
        expect(new Set(keys).size).toBe(kinds.length);
    });
});
