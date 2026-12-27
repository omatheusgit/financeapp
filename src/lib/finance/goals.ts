// Helpers for savings goals (pkg/finance/goals).

import type { GoalContributionCreateRequest, GoalContributionResponse, GoalProgress } from '@/models/finance_goal.ts';

/**
 * Converts a "YYYY-MM-DD" date to the unix time of noon on that day in the browser's time zone,
 * so the server reads the same calendar day in the client's time zone. Returns 0 for an empty
 * or invalid date (no target date).
 */
export function targetDateToUnixTime(date: string): number {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);

    if (!match) {
        return 0;
    }

    const year = Number(match[1]);
    const month = Number(match[2]);
    const day = Number(match[3]);
    const value = new Date(year, month - 1, day, 12, 0, 0);

    if (value.getFullYear() !== year || value.getMonth() !== month - 1 || value.getDate() !== day || year < 2000 || year >= 2200) {
        return 0;
    }

    return Math.floor(value.getTime() / 1000);
}

/**
 * Converts a unix time to a "YYYY-MM-DD" date in the browser's time zone. Returns '' for 0.
 */
export function unixTimeToTargetDate(unixTime: number): string {
    if (!unixTime) {
        return '';
    }

    const value = new Date(unixTime * 1000);

    return `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}-${String(value.getDate()).padStart(2, '0')}`;
}

// Whether this deposit is the one that takes the goal to its target.
export function completesGoal(progress: GoalProgress | undefined, amount: number): boolean {
    return !!progress && !progress.reached && amount >= progress.remaining;
}

export interface ContributionInput {
    readonly goalId: string;
    // Positive amount in centavos, before the sign of a withdrawal is applied.
    readonly amount: number;
    readonly withdraw: boolean;
    readonly accountId?: string | null;
    readonly transactionId?: string | null;
}

/**
 * Builds the body of contributions/add.json. A deposit holds an account (where the money is).
 * A withdrawal holds an account or an already-posted transaction. Empty values are not sent,
 * so the server reads them as "none" (0).
 */
export function buildContributionRequest(input: ContributionInput): GoalContributionCreateRequest {
    const request: { -readonly [K in keyof GoalContributionCreateRequest]: GoalContributionCreateRequest[K] } = {
        goalId: input.goalId,
        amount: input.withdraw ? -input.amount : input.amount
    };

    if (input.transactionId && input.transactionId !== '0') {
        request.transactionId = input.transactionId;
    } else if (input.accountId && input.accountId !== '0') {
        request.accountId = input.accountId;
    }

    return request;
}

/**
 * Whether a contribution form can be submitted: an integer amount between 1 and the limit and
 * a destination (account, or transaction when allowed). The limit is the transaction amount
 * when a transaction is picked.
 */
export function canSubmitContribution(input: { amount: number, accountId?: string | null, transactionId?: string | null, maxAmount: number, transactionMaxAmount?: number }): boolean {
    if (!Number.isInteger(input.amount) || input.amount < 1) {
        return false;
    }

    if (input.transactionId) {
        return input.amount <= (input.transactionMaxAmount ?? 0);
    }

    return !!input.accountId && input.amount <= input.maxAmount;
}

/**
 * Builds the contribution that links a just-saved transaction to a goal. Income, expense and
 * transfer all count, with the transaction amount as a positive number of centavos. Returns
 * null when no goal was picked, there is no transaction id, or the amount is not a positive
 * integer.
 */
export function buildTransactionGoalContribution(goalId: string | null | undefined, transactionId: string | null | undefined, amount: number): GoalContributionCreateRequest | null {
    const value = Math.abs(amount);

    if (!goalId || goalId === '0' || !transactionId || transactionId === '0' || !Number.isInteger(value) || value < 1) {
        return null;
    }

    return buildContributionRequest({ goalId, amount: value, withdraw: false, transactionId });
}

export interface ContributionMonthTotal {
    // "YYYY-MM" in the browser's time zone.
    readonly month: string;
    // Sum in centavos; withdrawals subtract.
    readonly total: number;
}

/**
 * Sums the contributions of a goal by month, newest month first, like the month columns of the
 * spreadsheet goals tab. A contribution counts in the month of its transaction when there is one,
 * otherwise in the month it was created.
 */
export function groupContributionsByMonth(items: readonly Pick<GoalContributionResponse, 'amount' | 'createdUnixTime' | 'transactionTime' | 'transactionFound'>[]): ContributionMonthTotal[] {
    const totals = new Map<string, number>();

    for (const item of items) {
        const unixTime = item.transactionFound ? item.transactionTime : item.createdUnixTime;
        const value = new Date(unixTime * 1000);
        const month = `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}`;
        totals.set(month, (totals.get(month) ?? 0) + item.amount);
    }

    return [...totals.entries()]
        .map(([month, total]) => ({ month, total }))
        .sort((a, b) => b.month.localeCompare(a.month));
}
