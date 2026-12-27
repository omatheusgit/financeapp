import { describe, expect, it } from 'vitest';

import { getBillPaidAnnouncement, getGoalSavedAnnouncement, getReviewDoneAnnouncement, getSavedAnnouncement } from '../announce_rules.ts';
import type { DailyInsightsResponse, MoodReason } from '@/models/finance_insights.ts';

function day(kind?: MoodReason['kind'], count = 1): DailyInsightsResponse {
    return { mood: kind ? 'worried' : 'good', reason: kind ? { kind: kind, count: count } : undefined, insights: [] };
}

describe('getSavedAnnouncement', () => {
    it('celebrates the habit of writing down an expense', () => {
        expect(getSavedAnnouncement('expense', false, day())).toEqual({ key: 'celebration.noted', party: true, full: 'expense' });
    });

    it('has no party with a problem, an unknown day or a future entry', () => {
        for (const daily of [day('safe_negative'), day('overdue_bills'), day('limits_over'), null]) {
            expect(getSavedAnnouncement('expense', false, daily).party).toBe(false);
        }

        expect(getSavedAnnouncement('income', true, day()).party).toBe(false);
    });
});

describe('getBillPaidAnnouncement', () => {
    it('says how many are still late, without a party', () => {
        expect(getBillPaidAnnouncement(true, day('overdue_bills', 2))).toEqual({ key: 'celebration.billPaidLate', count: 2, party: false });
        expect(getBillPaidAnnouncement(true, day('overdue_bills')).key).toBe('celebration.billPaidOneLate');
    });

    it('covers the screen when the last late bill is paid', () => {
        expect(getBillPaidAnnouncement(true, day()).full).toBe('always');
        expect(getBillPaidAnnouncement(false, day()).full).toBe('bill');
        expect(getBillPaidAnnouncement(true, day('limits_over')).party).toBe(false);
    });
});

describe('getGoalSavedAnnouncement', () => {
    it('covers the screen only for the save that completes the goal, and never with a problem', () => {
        expect(getGoalSavedAnnouncement(true, day()).full).toBe('always');
        expect(getGoalSavedAnnouncement(false, day()).full).toBeUndefined();
        expect(getGoalSavedAnnouncement(true, day('limits_over'))).toEqual({ key: 'celebration.saved', party: false });
    });
});

describe('getReviewDoneAnnouncement', () => {
    it('covers the screen only when nothing is wrong', () => {
        expect(getReviewDoneAnnouncement({ mood: 'great', insights: [] })).toMatchObject({ party: true, full: 'always' });
        expect(getReviewDoneAnnouncement({ mood: 'worried', reason: { kind: 'overdue_bills', count: 1 }, insights: [] }).full).toBeUndefined();
    });
});
