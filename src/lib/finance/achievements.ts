// Ordering and texts of the achievements screen, computer and phone (pkg/finance/achievements,
// docs/domain/achievements.md). The server decides what counts.

import type { AchievementsResponse, StreakKind } from '@/models/finance_achievement.ts';
import { type ReserveStep, getReserveStep } from '@/lib/finance_reserve.ts';

export type AchievementKind = 'goal' | StreakKind | 'reserve';

export interface DoneAchievement {
    key: string;
    kind: AchievementKind;
    month: string; // "YYYY-MM" when it was earned
    mark: number; // months of the streak or of the reserve, 0 for a goal
    name: string; // goals only
    targetAmount: number; // goals only
    step?: ReserveStep; // reserve only
}

export interface OpenAchievement {
    key: string;
    kind: 'purchase' | StreakKind | 'reserve';
    name: string; // purchases only
    current: number; // the reserve is in months, with one decimal
    total: number;
}

export const MAX_OPEN_ACHIEVEMENTS = 3;

// Order of the cards earned in the same month.
const KIND_ORDER: readonly AchievementKind[] = ['goal', 'saving', 'inBlack', 'withinLimits', 'billsOnTime', 'reserve'];

// The cards of what was earned, newest first. `monthOf` gives the "YYYY-MM" of a time in the
// time zone of the app.
export function getDoneAchievements(data: AchievementsResponse, monthOf: (unixTime: number) => string): DoneAchievement[] {
    const goals = [...data.goals].sort((a, b) => b.achievedUnixTime - a.achievedUnixTime);
    const list: DoneAchievement[] = goals.map(goal => ({
        key: `goal-${goal.goalId}`,
        kind: 'goal',
        month: monthOf(goal.achievedUnixTime),
        mark: 0,
        name: goal.name,
        targetAmount: goal.targetAmount
    }));

    for (const streak of data.streaks) {
        if (streak.earnedMark > 0) {
            list.push({ key: streak.kind, kind: streak.kind, month: streak.earnedMonth, mark: streak.bestStreak, name: '', targetAmount: 0 });
        }
    }

    if (data.reserve.earnedMark > 0) {
        list.push({ key: 'reserve', kind: 'reserve', month: data.reserve.earnedMonth, mark: data.reserve.earnedMark, name: '', targetAmount: 0, step: getReserveStep(data.reserve.earnedMark, data.reserve) });
    }

    // the sort is stable: goals keep their own order inside a month
    return list.sort((a, b) => b.month.localeCompare(a.month) || KIND_ORDER.indexOf(a.kind) - KIND_ORDER.indexOf(b.kind));
}

// What is being built, the closest to done first.
export function getOpenAchievements(data: AchievementsResponse): OpenAchievement[] {
    const list: OpenAchievement[] = data.inProgress.map((plan, index) => ({
        key: `purchase-${index}`,
        kind: 'purchase',
        name: plan.name,
        current: plan.paid,
        total: plan.count
    }));

    for (const streak of data.streaks) {
        if (streak.nextMark > 0 && streak.currentStreak > 0) {
            list.push({ key: streak.kind, kind: streak.kind, name: '', current: streak.currentStreak, total: streak.nextMark });
        }
    }

    if (data.reserve.available && data.reserve.nextMark > 0 && data.reserve.months > 0) {
        list.push({ key: 'reserve', kind: 'reserve', name: '', current: data.reserve.months / 10, total: data.reserve.nextMark });
    }

    return list.sort((a, b) => getOpenPercent(b) - getOpenPercent(a)).slice(0, MAX_OPEN_ACHIEVEMENTS);
}

export function getOpenPercent(item: OpenAchievement): number {
    return Math.min(100, item.current / item.total * 100);
}

// The first month of a run of `length` months that ends in `month` ("YYYY-MM").
export function getRunStartMonth(month: string, length: number): string {
    const [year, number] = month.split('-').map(Number) as [number, number];
    const index = year * 12 + number - 1 - (length - 1);

    return `${Math.floor(index / 12)}-${String(index % 12 + 1).padStart(2, '0')}`;
}

// Noon of the 15th: the same month in every time zone.
export function getMonthUnixTime(month: string): number {
    const [year, number] = month.split('-').map(Number) as [number, number];

    return Date.UTC(year, number - 1, 15, 12) / 1000;
}

// Nothing earned and no purchase paid off yet.
export function hasNoAchievements(data: AchievementsResponse): boolean {
    return data.count < 1 && data.purchases.length < 1;
}

export type AchievementTranslate = (key: string, values?: Record<string, unknown>) => string;

// What the texts need from the app: locale, money (hidden or not) and month names.
export interface AchievementTextContext {
    tt: AchievementTranslate;
    languageTag: string;
    formatCents: (cents: number) => string;
    formatYearMonth: (month: string) => string; // "YYYY-MM" -> month and year
    formatMonthName: (month: string) => string; // "YYYY-MM" -> month only
}

export function lowerFirst(text: string): string {
    return text.charAt(0).toLocaleLowerCase() + text.slice(1);
}

export function upperFirst(text: string): string {
    return text.charAt(0).toLocaleUpperCase() + text.slice(1);
}

// Portuguese writes month names in lower case inside a sentence.
export function inSentence(month: string, languageTag: string): string {
    return languageTag.startsWith('pt') ? month.toLocaleLowerCase() : month;
}

export function getDoneName(item: DoneAchievement, tt: AchievementTranslate): string {
    if (item.kind === 'goal') {
        return item.name;
    } else if (item.kind === 'reserve') {
        return item.mark === 1 ? tt('achievements.reserveOne') : tt('achievements.reserveMany', { count: item.mark });
    }

    return item.mark === 1 ? tt('achievements.oneMonth') : tt('achievements.record', { count: item.mark });
}

export function getDoneExplanation(item: DoneAchievement, context: AchievementTextContext): string {
    const { tt, languageTag, formatCents, formatYearMonth } = context;
    const formatMonthName = (month: string): string => inSentence(context.formatMonthName(month), languageTag);

    if (item.kind === 'goal') {
        return tt('achievements.text.goal', { amount: formatCents(item.targetAmount) });
    } else if (item.kind === 'reserve') {
        if (item.step) {
            return tt(item.step === 'green' ? 'achievements.text.reserveGreen' : 'achievements.text.reserveFull');
        }

        return item.mark === 1 ? tt('achievements.text.reserveOne') : tt('achievements.text.reserve', { count: item.mark });
    } else if (item.mark === 1) {
        return upperFirst(tt(`achievements.text.${item.kind}One`, { month: formatMonthName(item.month) }));
    }

    // the month names need the year only when the run crosses one
    const from = getRunStartMonth(item.month, item.mark);
    const format = from.slice(0, 4) === item.month.slice(0, 4) ? formatMonthName : (month: string) => inSentence(formatYearMonth(month), languageTag);

    return tt(`achievements.text.${item.kind}`, { from: format(from), to: format(item.month) });
}

export function getOpenName(item: OpenAchievement, tt: AchievementTranslate): string {
    return item.kind === 'purchase' ? item.name : tt(`achievements.kind.${item.kind}`);
}

// `formatMonths` writes the months of the reserve, which have one decimal.
export function getOpenText(item: OpenAchievement, tt: AchievementTranslate, formatMonths: (months: number) => string): string {
    if (item.kind === 'purchase') {
        const left = item.total - item.current;

        if (left < 1) {
            return tt('achievements.waitingStatement');
        }

        return left === 1 ? tt('achievements.oneLeft') : tt('achievements.installments', { current: item.current, total: item.total });
    } else if (item.kind === 'reserve') {
        return tt('achievements.reserveProgress', { current: formatMonths(item.current), total: item.total });
    }

    return tt('achievements.current', { current: item.current, total: item.total });
}
