// Pure helpers for the cash-flow projection page. The projection itself comes from
// pkg/finance/forecast; the "what if" entries live only in the browser and are applied here.

import type { ProjectionMonth } from '@/models/finance_forecast.ts';

export interface WhatIf {
    readonly id: number;
    readonly label: string;
    readonly amount: number; // centavos, positive = extra money in, negative = extra money out
    readonly monthIndex: number; // 0 = current month
    readonly recurring: boolean; // true: every month from monthIndex on; false: only in monthIndex
}

export interface ProjectionRow extends ProjectionMonth {
    readonly extra: number; // what-if amount of the month
    readonly adjustedEndBalance: number;
}

// Adds the what-if entries to the projected months and recomputes the running balance.
export function applyWhatIfs(months: readonly ProjectionMonth[], startBalance: number, whatIfs: readonly WhatIf[]): ProjectionRow[] {
    let balance = startBalance;

    return months.map((m, index) => {
        let extra = 0;

        for (const w of whatIfs) {
            if (w.recurring ? index >= w.monthIndex : index === w.monthIndex) {
                extra += w.amount;
            }
        }

        balance += m.net + extra;

        return { ...m, extra, adjustedEndBalance: balance };
    });
}

// The first month whose balance ends below zero, or -1.
export function getFirstNegativeMonthIndex(rows: readonly ProjectionRow[]): number {
    return rows.findIndex(r => r.adjustedEndBalance < 0);
}

// The lowest end-of-month balance of the horizon, or the start balance when there are no months.
export function getLowestBalance(rows: readonly ProjectionRow[], startBalance: number): number {
    return rows.reduce((low, r) => Math.min(low, r.adjustedEndBalance), startBalance);
}
