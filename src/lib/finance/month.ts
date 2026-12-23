// "Meu mês": the numbers of the month block of the desktop dashboard. Amounts are in centavos.

import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';

export interface MonthTotals {
    readonly income: number;
    readonly expense: number;
    /** Expense of each day of the month, day 1 first. */
    readonly days: number[];
    /** True when an amount in another currency could not be converted and was left out. */
    readonly incomplete: boolean;
}

/** A bar this many times taller than the second one is cut at the second one and labelled. */
export const BAR_OUTLIER_RATIO = 2.5;

/** Adds the daily amounts of one month; convert returns null when a currency has no rate. */
export function summarizeMonth(items: readonly TransactionDailyAmountsResponseItem[], dayCount: number,
    convert: (amount: number, currency: string) => number | null): MonthTotals {
    const days: number[] = new Array<number>(dayCount).fill(0);
    let income = 0;
    let expense = 0;
    let incomplete = false;

    for (const item of items) {
        const day = Number(item.date.slice(-2));

        for (const amount of item.amounts) {
            const itemIncome = convert(Number(amount.incomeAmount), amount.currency);
            const itemExpense = convert(Number(amount.expenseAmount), amount.currency);

            if (itemIncome === null || itemExpense === null) {
                incomplete = true;
                continue;
            }

            income += itemIncome;
            expense += itemExpense;

            if (day >= 1 && day <= dayCount) {
                days[day - 1] = (days[day - 1] as number) + itemExpense;
            }
        }
    }

    return { income, expense, days, incomplete };
}

export interface DayBar {
    readonly day: number;
    readonly amount: number;
    /** Height of the bar, 0 to 100. */
    readonly height: number;
    /** True when the bar was cut and needs its value written on top. */
    readonly cut: boolean;
}

export function getDayBars(days: readonly number[]): DayBar[] {
    const sorted = [...days].sort((a, b) => b - a);
    const max = sorted[0] ?? 0;
    const second = sorted[1] ?? 0;
    const ceiling = second > 0 && max > second * BAR_OUTLIER_RATIO ? second : max;

    return days.map((amount, index) => ({
        day: index + 1,
        amount,
        height: amount > 0 && ceiling > 0 ? Math.min(100, Math.max(4, Math.round(amount * 100 / ceiling))) : 0,
        cut: amount > ceiling
    }));
}
