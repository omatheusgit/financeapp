import type { ReserveResponse } from '@/models/finance_reserve.ts';

export interface ReserveCoverage extends ReserveResponse {
    readonly progress: number; // 0-100 towards RESERVE_TARGET_MONTHS
}

// A common reference for an emergency reserve; only used for the bar, not as advice.
export const RESERVE_TARGET_MONTHS = 6;

// The server calculates the reserve (pkg/finance/reserve); this only adds the bar.
// Null without a reserve or without spending to compare with.
export function getReserveCoverage(reserve: ReserveResponse | null): ReserveCoverage | null {
    if (!reserve || reserve.total <= 0 || reserve.monthlyCost <= 0) {
        return null;
    }

    return { ...reserve, progress: Math.min(100, Math.floor(reserve.total * 100 / (reserve.monthlyCost * RESERVE_TARGET_MONTHS))) };
}
