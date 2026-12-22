import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

export interface ReserveCoverage {
    readonly total: number; // centavos in reserve boxes
    readonly averageExpense: number; // centavos per month
    readonly months: number; // one decimal, rounded down
    readonly progress: number; // 0-100 towards RESERVE_TARGET_MONTHS
}

// A common reference for an emergency reserve; only used for the bar, not as advice.
export const RESERVE_TARGET_MONTHS = 6;

// How many months of usual spending the reserve boxes in the default currency cover.
// Null without a reserve or without spending history to compare with.
export function getReserveCoverage(boxes: readonly SavingsBoxResponse[], averageExpense: number, currency: string): ReserveCoverage | null {
    const total = boxes.filter(box => box.assetClass === 'reserve' && box.currency === currency)
        .reduce((sum, box) => sum + box.balance, 0);

    if (total <= 0 || averageExpense <= 0) {
        return null;
    }

    const months = Math.floor(total * 10 / averageExpense) / 10;

    return { total, averageExpense, months, progress: Math.min(100, Math.floor(total * 100 / (averageExpense * RESERVE_TARGET_MONTHS))) };
}
