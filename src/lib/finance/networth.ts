// Pure helpers for the net worth page. The numbers come from pkg/finance/networth.

import type { NetWorthPoint, NetWorthLocked, NetWorthResponse } from '@/models/finance_networth.ts';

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

// The two numbers under the net worth total, in centavos, or null when nothing is locked.
export function getNetWorthSplit(data: NetWorthResponse | null): { available: number, locked: number } | null {
    const locked = data?.locked ?? 0;
    return data && locked > 0 ? { available: data.netWorth - locked, locked } : null;
}

// Locked money among the accounts a screen adds up itself, in the currency of its total.
// balanceOf gives the balance the screen is using, or null when the account is not in its total;
// convert gives null when there is no exchange rate (the total leaves that account out too).
export function sumLockedAmount(
    locked: readonly NetWorthLocked[],
    balanceOf: (accountId: string) => number | null,
    convert: (amount: number, currency: string) => number | null
): number {
    return locked.reduce((sum, item) => {
        const balance = balanceOf(item.accountId);
        const amount = balance === null ? 0 : Math.min(item.amount, Math.max(balance, 0));
        return amount > 0 ? sum + (convert(amount, item.currency) ?? 0) : sum;
    }, 0);
}
