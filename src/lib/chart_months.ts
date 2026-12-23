// Which months the income and expense chart shows, and where its value axis stops.

export const MIN_MONTH_SLOT_WIDTH = 34;

export interface ChartMonthValues {
    readonly income: number;
    readonly expense: number;
}

// Starts at the first month with entries and keeps the most recent ones that fit.
export function getVisibleMonthStart(months: ChartMonthValues[], width: number): number {
    const first = months.findIndex(month => month.income !== 0 || month.expense !== 0);
    const start = first < 0 ? 0 : first;
    const fitting = width > 0 ? Math.max(1, Math.floor(width / MIN_MONTH_SLOT_WIDTH)) : months.length;

    return Math.max(start, months.length - fitting);
}

// When the largest value is more than 2.5 times the second one, the axis stops a bit above the second.
export function getValueAxisCap(values: number[]): number | undefined {
    const sorted = values.filter(value => value > 0).sort((a, b) => b - a);
    const [largest, second] = sorted;

    if (largest === undefined || second === undefined || largest <= second * 2.5) {
        return undefined;
    }

    return second * 1.15;
}
