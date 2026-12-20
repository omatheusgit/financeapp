// Pure helpers for the category limits page. Business rules (levels, which limit applies)
// live in pkg/finance/limits; these only shape what the page shows.

import type { CategoryLimitLevel, CategoryLimitStatusItem } from '@/models/finance_limit.ts';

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

const LEVEL_ORDER: Record<CategoryLimitLevel, number> = { over: 0, warning: 1, ok: 2 };

// Home dashboard order: over the limit first, then close to it, then the rest; inside a level,
// the highest percent first. Returns a new array.
export function sortLimitItemsByUrgency(items: readonly CategoryLimitStatusItem[]): CategoryLimitStatusItem[] {
    return [...items].sort((a, b) =>
        (LEVEL_ORDER[a.level] ?? 3) - (LEVEL_ORDER[b.level] ?? 3)
        || b.percent - a.percent
        || a.limitId.localeCompare(b.limitId));
}

// What the home shows for a limit: "exceeded" from 100% (the server level "over" starts only
// above 100%, so spending exactly the limit already counts), "warning" from 80%.
export type LimitAlertLevel = 'warning' | 'exceeded';

export function getLimitAlertLevel(item: Pick<CategoryLimitStatusItem, 'percent' | 'level'>): LimitAlertLevel | null {
    if (item.level === 'over' || item.percent >= 100) {
        return 'exceeded';
    }

    if (item.level === 'warning' || item.percent >= 80) {
        return 'warning';
    }

    return null;
}

export function getLimitAlertColor(level: LimitAlertLevel | null): string {
    switch (level) {
        case 'exceeded':
            return 'error';
        case 'warning':
            return 'warning';
        default:
            return 'success';
    }
}

export interface LimitAlert {
    readonly categoryId: string;
    readonly level: LimitAlertLevel;
    readonly percent: number;
}

function getLimitAlertKey(categoryId: string, year: number, month: number, level: LimitAlertLevel): string {
    return `${categoryId}:${year}-${String(month).padStart(2, '0')}:${level}`;
}

// Picks the (category, month, level) combinations that were not shown yet. `shown` holds the
// keys already shown; the returned `shown` keeps only keys of the given month, so the stored
// list does not grow forever. A category that jumps from ok to exceeded gets one alert, for
// the exceeded level only. One that was already warned and then crosses 100% gets a second one.
export function pickNewLimitAlerts(items: readonly CategoryLimitStatusItem[], year: number, month: number, shown: readonly string[]): { alerts: LimitAlert[], shown: string[] } {
    const monthPrefix = `-${String(month).padStart(2, '0')}:`;
    const kept = new Set(shown.filter(key => key.includes(`:${year}${monthPrefix}`)));
    const alerts: LimitAlert[] = [];

    for (const item of items) {
        const level = getLimitAlertLevel(item);

        if (!level) {
            continue;
        }

        const key = getLimitAlertKey(item.categoryId, year, month, level);

        if (kept.has(key)) {
            continue;
        }

        // A warning is not worth a toast once the exceeded one was shown.
        if (level === 'warning' || !kept.has(getLimitAlertKey(item.categoryId, year, month, 'exceeded'))) {
            alerts.push({ categoryId: item.categoryId, level, percent: item.percent });
        }

        kept.add(key);
    }

    return { alerts, shown: [...kept] };
}
