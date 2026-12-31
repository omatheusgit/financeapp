// What to celebrate after a save (genz/regras-financeiras.md): no party while there is a problem,
// and the habit or the paid debt is what is celebrated, never the spending itself.
import { getReserveStep } from './finance_reserve.ts';
import type { AchievementPurchaseResponse, AchievementsResponse } from '@/models/finance_achievement.ts';
import type { DailyInsightsResponse } from '@/models/finance_insights.ts';

export interface Announcement {
    readonly key: string; // locale key of the title
    readonly count?: number;
    readonly textKey?: string;
    // purchases just paid off: the name of a single one and what stops being paid each month
    readonly purchase?: { readonly name?: string, readonly amount: number | null };
    readonly party: boolean; // confetti and a happy face
    readonly full?: 'expense' | 'bill' | 'always'; // may cover the screen: the first of the day of that kind, or always
}

export type SavedKind = 'expense' | 'income' | 'goal';

// Money that does not cover the month, a late bill or a limit over. An overdue goal comes before a
// limit in the reason of the day, so it may hide one and counts too. Unknown counts as a problem.
export function hasProblem(daily: DailyInsightsResponse | null): boolean {
    const kind = daily?.reason?.kind;
    return !daily || kind === 'safe_negative' || kind === 'overdue_bills' || kind === 'limits_over' || kind === 'goal_overdue';
}

export function getSavedAnnouncement(kind: SavedKind, future: boolean, daily: DailyInsightsResponse | null): Announcement {
    const party = !future && !hasProblem(daily);

    switch (kind) {
        case 'goal':
            return { key: 'celebration.saved', party: party };
        case 'income':
            return { key: 'celebration.incomeSaved', party: party };
        default:
            return { key: party ? 'celebration.noted' : 'celebration.expenseSaved', party: party, full: party ? 'expense' : undefined };
    }
}

// Money put aside for a goal or a savings box; "completed" is the save that reached the goal.
export function getGoalSavedAnnouncement(completed: boolean, daily: DailyInsightsResponse | null): Announcement {
    if (hasProblem(daily)) {
        return { key: 'celebration.saved', party: false };
    }

    return completed
        ? { key: 'celebration.goalReached', textKey: 'celebration.goalReachedText', party: true, full: 'always' }
        : { key: 'celebration.saved', party: true };
}

// The last entry of the review queue was confirmed.
export function getReviewDoneAnnouncement(daily: DailyInsightsResponse | null): Announcement {
    const party = !hasProblem(daily);
    return { key: 'celebration.reviewDone', party: party, full: party ? 'always' : undefined };
}

export function getPurchaseKey(purchase: AchievementPurchaseResponse): string {
    return `purchase:${purchase.planId}`;
}

// A purchase is finished when the statement with its last installment is paid, so those of the
// payment just made carry its time.
export function getFinishedPurchases(data: AchievementsResponse, paidUnixTime: number): AchievementPurchaseResponse[] {
    return data.purchases.filter(purchase => purchase.finishedUnixTime === paidUnixTime && data.unseen.includes(getPurchaseKey(purchase)));
}

// Replaces "bill paid": there are never two parties.
function getPaidOffAnnouncement(finished: AchievementPurchaseResponse[], daily: DailyInsightsResponse | null): Announcement {
    const party = !hasProblem(daily);
    const one = finished.length === 1;

    return {
        key: one ? 'celebration.purchasePaidOff' : 'celebration.purchasesPaidOff',
        count: finished.length,
        purchase: {
            name: one ? finished[0]?.name : undefined,
            amount: finished.some(purchase => purchase.otherCurrency) ? null : finished.reduce((sum, purchase) => sum + purchase.lastAmount, 0)
        },
        party: party,
        full: party ? 'always' : undefined
    };
}

// The longest balloon text, after which the name is left out (docs/design/assistente-regras.md).
const MAX_BALLOON_TEXT = 60;

export interface AchievementNews {
    readonly keys: string[];
    readonly key: string; // locale key of the balloon
    readonly shortKey?: string; // used when the text with the name is too long
    readonly name?: string;
    readonly nameKey?: string; // locale key of the name
    readonly count?: number;
}

// What the loose assistant says about achievements found without an action of the user.
export function getAchievementNews(data: AchievementsResponse): AchievementNews | null {
    const keys = data.unseen;

    if (keys.length > 1) {
        return { keys: keys, key: 'companion.newAchievements', count: keys.length };
    }

    const [kind, id] = (keys[0] ?? '').split(':');

    if (kind === 'purchase') {
        const purchase = data.purchases.find(item => item.planId === id);
        return purchase ? { keys: keys, key: 'companion.purchasePaidOff', shortKey: 'companion.purchasePaidOffShort', name: purchase.name } : null;
    }

    const step = kind === 'reserve' ? getReserveStep(Number(id), data.reserve) : undefined;

    if (step) {
        return { keys: keys, key: step === 'green' ? 'companion.reserveGreen' : 'companion.reserveFull' };
    }

    return kind ? { keys: keys, key: 'companion.newAchievement', nameKey: `achievements.kind.${kind}` } : null;
}

export function getNewsText(news: AchievementNews, translate: (key: string, values: Record<string, unknown>) => string): string {
    const name = news.nameKey ? translate(news.nameKey, {}) : news.name;
    const text = translate(news.key, { name: name, count: news.count });

    return news.shortKey && text.length > MAX_BALLOON_TEXT ? translate(news.shortKey, {}) : text;
}

export function getBillPaidAnnouncement(wasOverdue: boolean, daily: DailyInsightsResponse | null, finished: AchievementPurchaseResponse[] = []): Announcement {
    if (finished.length) {
        return getPaidOffAnnouncement(finished, daily);
    }

    const late = daily?.reason?.kind === 'overdue_bills' ? daily.reason.count : 0;

    if (late > 0) {
        return { key: late === 1 ? 'celebration.billPaidOneLate' : 'celebration.billPaidLate', count: late, party: false };
    }

    if (hasProblem(daily)) {
        return { key: 'celebration.billPaid', party: false };
    }

    return wasOverdue
        ? { key: 'celebration.overdueCleared', party: true, full: 'always' }
        : { key: 'celebration.billPaid', party: true, full: 'bill' };
}
