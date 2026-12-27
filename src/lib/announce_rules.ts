// What to celebrate after a save (genz/regras-financeiras.md): no party while there is a problem,
// and the habit or the paid debt is what is celebrated, never the spending itself.
import type { DailyInsightsResponse } from '@/models/finance_insights.ts';

export interface Announcement {
    readonly key: string; // locale key of the title
    readonly count?: number;
    readonly textKey?: string;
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

export function getBillPaidAnnouncement(wasOverdue: boolean, daily: DailyInsightsResponse | null): Announcement {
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
