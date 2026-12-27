import { describe, expect, test } from 'vitest';

import { getDoneAchievements, getMonthUnixTime, getOpenAchievements, getRunStartMonth, hasNoAchievements } from '@/lib/finance/achievements.ts';
import type { AchievementsResponse, AchievementStreakResponse, StreakKind } from '@/models/finance_achievement.ts';

function streak(kind: StreakKind, values: Partial<AchievementStreakResponse> = {}): AchievementStreakResponse {
    return { kind, marks: [1, 3, 6], earnedMark: 0, bestStreak: 0, earnedMonth: '', currentStreak: 0, nextMark: 1, ...values };
}

function data(values: Partial<AchievementsResponse> = {}): AchievementsResponse {
    return {
        count: 0, goals: [], purchases: [], freedPerMonth: 0, paidOffTotal: 0, inProgress: [], streaks: [],
        unseen: [], reserve: { available: false, months: 0, earnedMark: 0, earnedMonth: '', nextMark: 1 },
        ...values
    };
}

const monthOf = (unixTime: number) => new Date(unixTime * 1000).toISOString().substring(0, 7);
const goal = (goalId: string, month: string) => ({ goalId, name: `Meta ${goalId}`, targetAmount: 100, achievedUnixTime: getMonthUnixTime(month) });

describe('getDoneAchievements', () => {
    test('newest first, goals before the streaks of the same month', () => {
        const list = getDoneAchievements(data({
            goals: [goal('1', '2027-01'), goal('2', '2027-05')],
            streaks: [
                streak('billsOnTime', { earnedMark: 6, bestStreak: 6, earnedMonth: '2027-06' }),
                streak('saving', { earnedMark: 6, bestStreak: 6, earnedMonth: '2027-06' }),
                streak('withinLimits', { earnedMark: 1, bestStreak: 1, earnedMonth: '2027-05' }),
                streak('inBlack')
            ],
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3 }
        }), monthOf);

        expect(list.map(item => item.key)).toEqual(['saving', 'billsOnTime', 'goal-2', 'withinLimits', 'reserve', 'goal-1']);
    });
});

describe('getOpenAchievements', () => {
    test('keeps the three closest to done', () => {
        const list = getOpenAchievements(data({
            inProgress: [{ name: 'Sofá', paid: 9, count: 10 }, { name: 'Notebook', paid: 10, count: 18 }],
            streaks: [streak('saving', { currentStreak: 4, nextMark: 6 }), streak('inBlack'), streak('billsOnTime', { currentStreak: 6, nextMark: 0 })],
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3 }
        }));

        expect(list.map(item => item.key)).toEqual(['purchase-0', 'saving', 'purchase-1']);
    });

    test('gives the reserve in months and leaves out what has not started', () => {
        const list = getOpenAchievements(data({
            streaks: [streak('saving')],
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3 }
        }));

        expect(list).toEqual([{ key: 'reserve', kind: 'reserve', name: '', current: 1.6, total: 3 }]);
    });
});

describe('getRunStartMonth', () => {
    test('goes back across years', () => {
        expect(getRunStartMonth('2027-06', 6)).toBe('2027-01');
        expect(getRunStartMonth('2027-02', 6)).toBe('2026-09');
        expect(getRunStartMonth('2027-01', 1)).toBe('2027-01');
    });
});

describe('hasNoAchievements', () => {
    test('a paid-off purchase is already something to show', () => {
        expect(hasNoAchievements(data())).toBe(true);
        expect(hasNoAchievements(data({ purchases: [{ planId: '1', name: 'Sofá', count: 10, lastAmount: 1, totalAmount: 10, otherCurrency: false, finishedUnixTime: 1 }] }))).toBe(false);
    });
});
