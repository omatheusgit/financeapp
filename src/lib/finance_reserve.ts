import type { ReserveResponse, ReserveSettingsRequest } from '@/models/finance_reserve.ts';

export type ReserveStage = 'building' | 'green' | 'full';

export interface ReserveCoverage extends ReserveResponse {
    readonly stage: ReserveStage;
    readonly target: number; // months the bar goes to: the green step, then the full one
    readonly progress: number; // 0-100 towards target
    readonly needsCost: boolean; // no monthly cost to compare with: no months or bar, only the button to inform it
}

export const RESERVE_MAX_MONTHS = 60;
export const RESERVE_MAX_MONTHLY_COST = 10000000000000; // centavos, as the server

export type ReserveStep = 'green' | 'full';

// The milestones of 6 and 12 months are the green light and the complete reserve (ADR-0041) only
// while the owner keeps them as the steps.
export function getReserveStep(mark: number, reserve: { greenMonths: number, fullMonths: number }): ReserveStep | undefined {
    if (mark === 12 && reserve.fullMonths === 12) {
        return 'full';
    }

    return mark === 6 && reserve.greenMonths === 6 ? 'green' : undefined;
}

// The server calculates the reserve (pkg/finance/reserve); this only adds the stage and the bar.
// Null without a reserve.
export function getReserveCoverage(reserve: ReserveResponse | null): ReserveCoverage | null {
    if (!reserve || reserve.total <= 0) {
        return null;
    }

    if (reserve.monthlyCost <= 0) {
        return { ...reserve, stage: 'building', target: reserve.greenMonths, progress: 0, needsCost: true };
    }

    const stage: ReserveStage = reserve.months >= reserve.fullMonths ? 'full' : reserve.months >= reserve.greenMonths ? 'green' : 'building';
    const target = stage === 'building' ? reserve.greenMonths : reserve.fullMonths;

    return { ...reserve, stage, target, progress: Math.min(100, Math.floor(reserve.total * 100 / (reserve.monthlyCost * target))), needsCost: false };
}

// The settings typed in the form, or null when the server would refuse them.
export function getReserveSettings(monthlyCost: number | null, greenText: string, fullText: string): ReserveSettingsRequest | null {
    const months = (text: string): number => /^\s*\d{1,2}\s*$/.test(text) ? Number(text) : 0;
    const greenMonths = months(greenText);
    const fullMonths = months(fullText);

    if (monthlyCost === null || !Number.isInteger(monthlyCost) || monthlyCost < 0 || monthlyCost > RESERVE_MAX_MONTHLY_COST
        || greenMonths < 1 || fullMonths > RESERVE_MAX_MONTHS || greenMonths > fullMonths) {
        return null;
    }

    return { monthlyCost, greenMonths, fullMonths };
}
