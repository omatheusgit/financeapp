import { describe, expect, test } from 'vitest';

import {
    type AchievementTextContext, type DoneAchievement, type OpenAchievement,
    getDoneAchievements, getDoneExplanation, getDoneName, getMonthUnixTime, getOpenAchievements, getOpenName, getOpenText,
    getRunStartMonth, hasNoAchievements, inSentence, lowerFirst, upperFirst
} from '@/lib/finance/achievements.ts';
import type { AchievementsResponse, AchievementStreakResponse, StreakKind } from '@/models/finance_achievement.ts';

function streak(kind: StreakKind, values: Partial<AchievementStreakResponse> = {}): AchievementStreakResponse {
    return { kind, marks: [1, 3, 6], earnedMark: 0, bestStreak: 0, earnedMonth: '', currentStreak: 0, nextMark: 1, ...values };
}

function data(values: Partial<AchievementsResponse> = {}): AchievementsResponse {
    return {
        count: 0, goals: [], purchases: [], freedPerMonth: 0, paidOffTotal: 0, inProgress: [], streaks: [],
        unseen: [], reserve: { available: false, months: 0, earnedMark: 0, earnedMonth: '', nextMark: 1, greenMonths: 6, fullMonths: 12 },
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
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3, greenMonths: 6, fullMonths: 12 }
        }), monthOf);

        expect(list.map(item => item.key)).toEqual(['saving', 'billsOnTime', 'goal-2', 'withinLimits', 'reserve', 'goal-1']);
    });
});

describe('getOpenAchievements', () => {
    test('keeps the three closest to done', () => {
        const list = getOpenAchievements(data({
            inProgress: [{ name: 'Sofá', paid: 9, count: 10 }, { name: 'Notebook', paid: 10, count: 18 }],
            streaks: [streak('saving', { currentStreak: 4, nextMark: 6 }), streak('inBlack'), streak('billsOnTime', { currentStreak: 6, nextMark: 0 })],
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3, greenMonths: 6, fullMonths: 12 }
        }));

        expect(list.map(item => item.key)).toEqual(['purchase-0', 'saving', 'purchase-1']);
    });

    test('gives the reserve in months and leaves out what has not started', () => {
        const list = getOpenAchievements(data({
            streaks: [streak('saving')],
            reserve: { available: true, months: 16, earnedMark: 1, earnedMonth: '2027-04', nextMark: 3, greenMonths: 6, fullMonths: 12 }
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

const translate = (key: string, values?: Record<string, unknown>) => values ? `${key} ${JSON.stringify(values)}` : key;
const context: AchievementTextContext = {
    tt: translate,
    languageTag: 'pt-BR',
    formatCents: cents => `R$ ${cents}`,
    formatYearMonth: month => `Mês ${month}`,
    formatMonthName: month => `Nome ${month}`
};
const done = (values: Partial<DoneAchievement>): DoneAchievement => ({ key: 'saving', kind: 'saving', month: '2027-06', mark: 3, name: '', targetAmount: 0, ...values });

describe('achievement texts', () => {
    test('change the case of the first letter, and of month names only in Portuguese', () => {
        expect(lowerFirst('Falta 1')).toBe('falta 1');
        expect(upperFirst('em junho')).toBe('Em junho');
        expect(inSentence('Junho', 'pt-BR')).toBe('junho');
        expect(inSentence('June', 'en-US')).toBe('June');
    });

    test('name what was earned', () => {
        expect(getDoneName(done({ kind: 'goal', name: 'Viagem' }), translate)).toBe('Viagem');
        expect(getDoneName(done({ mark: 1 }), translate)).toBe('achievements.oneMonth');
        expect(getDoneName(done({ mark: 6 }), translate)).toBe('achievements.record {"count":6}');
        expect(getDoneName(done({ kind: 'reserve', mark: 1 }), translate)).toBe('achievements.reserveOne');
        expect(getDoneName(done({ kind: 'reserve', mark: 3 }), translate)).toBe('achievements.reserveMany {"count":3}');
    });

    test('explain the green light and the complete reserve', () => {
        expect(getDoneExplanation(done({ kind: 'reserve', mark: 6, step: 'green' }), context)).toBe('achievements.text.reserveGreen');
        expect(getDoneExplanation(done({ kind: 'reserve', mark: 12, step: 'full' }), context)).toBe('achievements.text.reserveFull');
        expect(getDoneExplanation(done({ kind: 'reserve', mark: 6 }), context)).toBe('achievements.text.reserve {"count":6}');
    });

    test('explain it, with the year only when the run crosses one', () => {
        expect(getDoneExplanation(done({ kind: 'goal', targetAmount: 100 }), context)).toBe('achievements.text.goal {"amount":"R$ 100"}');
        expect(getDoneExplanation(done({ kind: 'reserve', mark: 1 }), context)).toBe('achievements.text.reserveOne');
        expect(getDoneExplanation(done({ kind: 'inBlack', mark: 1 }), context)).toBe('Achievements.text.inBlackOne {"month":"nome 2027-06"}');
        expect(getDoneExplanation(done({ mark: 3 }), context)).toBe('achievements.text.saving {"from":"nome 2027-04","to":"nome 2027-06"}');
        expect(getDoneExplanation(done({ mark: 3, month: '2027-01' }), context))
            .toBe('achievements.text.saving {"from":"mês 2026-11","to":"mês 2027-01"}');
    });

    test('say how far what is open is', () => {
        const open = (values: Partial<OpenAchievement>): OpenAchievement => ({ key: 'purchase-0', kind: 'purchase', name: 'Sofá', current: 3, total: 10, ...values });
        const text = (item: OpenAchievement) => getOpenText(item, translate, months => `${months}`.replace('.', ','));

        expect(getOpenName(open({}), translate)).toBe('Sofá');
        expect(getOpenName(open({ kind: 'saving' }), translate)).toBe('achievements.kind.saving');
        expect(text(open({}))).toBe('achievements.installments {"current":3,"total":10}');
        expect(text(open({ current: 9 }))).toBe('achievements.oneLeft');
        expect(text(open({ current: 10 }))).toBe('achievements.waitingStatement');
        expect(text(open({ kind: 'reserve', current: 1.6, total: 3 }))).toBe('achievements.reserveProgress {"current":"1,6","total":3}');
        expect(text(open({ kind: 'saving' }))).toBe('achievements.current {"current":3,"total":10}');
    });
});
