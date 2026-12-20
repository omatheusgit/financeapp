// Limit alert helpers shared by the home widgets and the limit status store. They live directly in
// src/lib (not in a subfolder) because the store is in the vite common chunk.

import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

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
        if (level === 'exceeded' || !kept.has(getLimitAlertKey(item.categoryId, year, month, 'exceeded'))) {
            alerts.push({ categoryId: item.categoryId, level, percent: item.percent });
        }

        kept.add(key);
    }

    return { alerts, shown: [...kept] };
}
