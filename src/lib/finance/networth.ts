// Pure helpers for the net worth page. The numbers come from pkg/finance/networth.

import type { NetWorthPoint } from '@/models/finance_networth.ts';

export interface NetWorthRow extends NetWorthPoint {
    readonly change: number | null; // difference to the previous month, null for the oldest point
    readonly barPercent: number; // 0-100 of the largest absolute value in the list
}

// Rows for the month list, newest first, with the change against the previous month and a bar
// size relative to the largest absolute net worth.
export function buildNetWorthRows(history: readonly NetWorthPoint[]): NetWorthRow[] {
    const largest = history.reduce((max, p) => Math.max(max, Math.abs(p.netWorth)), 0);

    const rows = history.map((p, index) => ({
        ...p,
        change: index > 0 ? p.netWorth - history[index - 1]!.netWorth : null,
        barPercent: largest > 0 ? Math.round(Math.abs(p.netWorth) * 100 / largest) : 0
    }));
    // Months before the first entry are all zero: they take no room. The current month stays.
    const first = rows.findIndex(row => row.netWorth !== 0);

    return rows.slice(first < 0 ? Math.max(rows.length - 1, 0) : first).reverse();
}
