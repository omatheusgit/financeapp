// Achievements (pkg/finance/achievements, docs/domain/achievements.md). Amounts are integers in centavos.

export type StreakKind = 'saving' | 'inBlack' | 'withinLimits' | 'billsOnTime';

export interface AchievementGoalResponse {
    goalId: string;
    name: string;
    targetAmount: number;
    achievedUnixTime: number;
}

export interface AchievementPurchaseResponse {
    planId: string;
    name: string;
    count: number;
    lastAmount: number;
    totalAmount: number;
    finishedUnixTime: number;
    otherCurrency: boolean; // amounts not in the default currency
}

export interface AchievementInProgressResponse {
    name: string;
    paid: number;
    count: number;
}

export interface AchievementStreakResponse {
    kind: StreakKind;
    marks: number[];
    earnedMark: number;
    bestStreak: number;
    earnedMonth: string; // "YYYY-MM", "" when none
    currentStreak: number;
    nextMark: number;
}

export interface AchievementReserveResponse {
    available: boolean;
    months: number; // tenths: 25 is two months and a half
    earnedMark: number;
    earnedMonth: string;
    nextMark: number;
    greenMonths: number; // steps of the owner (pkg/finance/reserve)
    fullMonths: number;
}

export interface AchievementsResponse {
    count: number;
    goals: AchievementGoalResponse[];
    purchases: AchievementPurchaseResponse[];
    freedPerMonth: number;
    paidOffTotal: number;
    inProgress: AchievementInProgressResponse[];
    streaks: AchievementStreakResponse[];
    reserve: AchievementReserveResponse;
    unseen: string[]; // keys not announced yet, such as "purchase:12" or "saving:6"
}

export interface AchievementsSeenResponse {
    marked: string[];
}
