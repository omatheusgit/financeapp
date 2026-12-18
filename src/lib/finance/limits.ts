// Pure helpers for the category limits page. Business rules (levels, which limit applies)
// live in pkg/finance/limits; these only shape what the page shows.

import type { CategoryLimitLevel } from '@/models/finance_limit.ts';

export interface LimitYearMonth {
    readonly year: number;
    readonly month: number; // 1-12
}

export function getCurrentLimitYearMonth(now: Date = new Date()): LimitYearMonth {
    return { year: now.getFullYear(), month: now.getMonth() + 1 };
}

export function shiftLimitYearMonth(value: LimitYearMonth, months: number): LimitYearMonth {
    const index = value.year * 12 + (value.month - 1) + months;
    return { year: Math.floor(index / 12), month: (index % 12 + 12) % 12 + 1 };
}

// Vuetify theme color of a level: green under 80%, amber from 80% to 100%, red over 100%.
export function getLimitLevelColor(level: CategoryLimitLevel): string {
    switch (level) {
        case 'over':
            return 'error';
        case 'warning':
            return 'warning';
        default:
            return 'success';
    }
}

// The progress bar is capped at 100%; the percent text shows the real value.
export function getLimitProgressValue(percent: number): number {
    if (!Number.isFinite(percent) || percent < 0) {
        return 0;
    }

    return Math.min(percent, 100);
}
