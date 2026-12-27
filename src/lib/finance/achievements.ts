// Ordering and text parameters of the achievements screen (pkg/finance/achievements,
// docs/domain/achievements.md). The server decides what counts.

import type { AchievementsResponse, StreakKind } from '@/models/finance_achievement.ts';

export type AchievementKind = 'goal' | StreakKind | 'reserve';

export interface DoneAchievement {
    key: string;
    kind: AchievementKind;
    month: string; // "YYYY-MM" when it was earned
    mark: number; // months of the streak or of the reserve, 0 for a goal
    name: string; // goals only
    targetAmount: number; // goals only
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
        list.push({ key: 'reserve', kind: 'reserve', month: data.reserve.earnedMonth, mark: data.reserve.earnedMark, name: '', targetAmount: 0 });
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
