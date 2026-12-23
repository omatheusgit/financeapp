// What an expense being typed does to the limit of its category, shown before it is saved.
// Levels follow pkg/finance/limits: warning from 80%, over above 100%.

import type { CategoryLimitLevel, CategoryLimitStatusItem } from '@/models/finance_limit.ts';

export interface LimitEffect {
    readonly level: CategoryLimitLevel;
    // the category that has the limit, which may be the parent of the chosen one
    readonly categoryId: string;
    // centavos over the limit when the level is "over", left of it otherwise
    readonly amount: number;
}

// A limit of the chosen category or of its parent; when both exist, the one left tighter wins.
// `alreadyCounted` is what the month total already holds of this same expense (when editing).
export function getLimitEffect(items: readonly CategoryLimitStatusItem[], categoryId: string, parentId: string | undefined,
    amount: number, alreadyCounted = 0): LimitEffect | null {
    let tightest: { categoryId: string, left: number, limit: number } | null = null;

    for (const item of items) {
        if (item.categoryId !== categoryId && item.categoryId !== parentId) {
            continue;
        }

        const left = item.limit - item.spent + alreadyCounted - amount;

        if (!tightest || left < tightest.left) {
            tightest = { categoryId: item.categoryId, left: left, limit: item.limit };
        }
    }

    if (!tightest) {
        return null;
    }

    if (tightest.left < 0) {
        return { level: 'over', categoryId: tightest.categoryId, amount: -tightest.left };
    }

    const level: CategoryLimitLevel = (tightest.limit - tightest.left) * 100 >= tightest.limit * 80 ? 'warning' : 'ok';

    return { level: level, categoryId: tightest.categoryId, amount: tightest.left };
}
