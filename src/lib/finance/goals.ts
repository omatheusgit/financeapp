// Helpers for savings goals (pkg/finance/goals).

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
