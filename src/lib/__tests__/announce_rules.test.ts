import { describe, expect, it } from 'vitest';

import { getAchievementNews, getBillPaidAnnouncement, getFinishedPurchases, getGoalSavedAnnouncement, getNewsText, getReviewDoneAnnouncement, getSavedAnnouncement } from '../announce_rules.ts';
import type { AchievementPurchaseResponse, AchievementsResponse } from '@/models/finance_achievement.ts';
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

function purchase(planId: string, more: Partial<AchievementPurchaseResponse> = {}): AchievementPurchaseResponse {
    return { planId, name: `Compra ${planId}`, count: 2, lastAmount: 15000, totalAmount: 30000, finishedUnixTime: 100, otherCurrency: false, ...more };
}

function achievements(unseen: string[], purchases: AchievementPurchaseResponse[] = []): AchievementsResponse {
    return {
        count: 0, goals: [], purchases, freedPerMonth: 0, paidOffTotal: 0, inProgress: [], streaks: [],
        reserve: { available: false, months: 0, earnedMark: 0, earnedMonth: '', nextMark: 1, greenMonths: 6, fullMonths: 12 }, unseen
    };
}

describe('a purchase finished by a statement payment', () => {
    it('is the unseen one paid at that time', () => {
        const data = achievements(['purchase:1', 'purchase:2'], [purchase('1'), purchase('2', { finishedUnixTime: 90 }), purchase('3')]);

        expect(getFinishedPurchases(data, 100).map(item => item.planId)).toEqual(['1']);
    });

    it('replaces the bill celebration, without a party when there is a problem', () => {
        expect(getBillPaidAnnouncement(true, day(), [purchase('1')])).toMatchObject({
            key: 'celebration.purchasePaidOff', party: true, full: 'always', purchase: { name: 'Compra 1', amount: 15000 }
        });
        expect(getBillPaidAnnouncement(false, day(), [purchase('1'), purchase('2')])).toMatchObject({
            key: 'celebration.purchasesPaidOff', count: 2, purchase: { amount: 30000 }
        });
        expect(getBillPaidAnnouncement(false, day('limits_over'), [purchase('1', { otherCurrency: true })]))
            .toMatchObject({ party: false, full: undefined, purchase: { amount: null } });
    });
});

describe('getAchievementNews', () => {
    const translate = (key: string, values: Record<string, unknown>) => key === 'companion.purchasePaidOff' ? `Compra quitada: ${values['name']}.` : key;

    it('says nothing without news, and one balloon for several', () => {
        expect(getAchievementNews(achievements([]))).toBeNull();
        expect(getAchievementNews(achievements(['saving:3', 'reserve:1']))).toMatchObject({ key: 'companion.newAchievements', count: 2 });
        expect(getAchievementNews(achievements(['saving:3']))).toMatchObject({ nameKey: 'achievements.kind.saving' });
    });

    it('says green light at 6 and complete reserve at 12, while those are the steps', () => {
        expect(getAchievementNews(achievements(['reserve:6']))).toEqual({ keys: ['reserve:6'], key: 'companion.reserveGreen' });
        expect(getAchievementNews(achievements(['reserve:12']))).toEqual({ keys: ['reserve:12'], key: 'companion.reserveFull' });
        expect(getAchievementNews(achievements(['reserve:3']))).toMatchObject({ key: 'companion.newAchievement', nameKey: 'achievements.kind.reserve' });

        const other = achievements(['reserve:6']);
        other.reserve.greenMonths = 9;
        expect(getAchievementNews(other)).toMatchObject({ key: 'companion.newAchievement' });
    });

    it('leaves a long name out', () => {
        const news = (name: string) => getNewsText(getAchievementNews(achievements(['purchase:1'], [purchase('1', { name })]))!, translate);

        expect(news('Sofá')).toBe('Compra quitada: Sofá.');
        expect(news('x'.repeat(60))).toBe('companion.purchasePaidOffShort');
    });
});
