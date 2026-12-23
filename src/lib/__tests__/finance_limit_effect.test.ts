import { describe, expect, test } from 'vitest';

import { getLimitEffect } from '@/lib/finance_limit_effect.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

function limit(categoryId: string, amount: number, spent: number): CategoryLimitStatusItem {
    return { categoryId, limit: amount, spent } as CategoryLimitStatusItem;
}

describe('getLimitEffect', () => {
    test('is nothing without a limit for the category or its parent', () => {
        expect(getLimitEffect([limit('9', 10000, 0)], '1', '2', 500)).toBeNull();
    });

    test('tells what is left, and warns from 80%', () => {
        expect(getLimitEffect([limit('1', 10000, 2000)], '1', undefined, 1000)).toEqual({ level: 'ok', categoryId: '1', amount: 7000 });
        expect(getLimitEffect([limit('1', 10000, 7000)], '1', undefined, 1000)).toEqual({ level: 'warning', categoryId: '1', amount: 2000 });
        expect(getLimitEffect([limit('1', 10000, 9000)], '1', undefined, 1000)).toEqual({ level: 'warning', categoryId: '1', amount: 0 });
    });

    test('tells how much the expense passes the limit', () => {
        expect(getLimitEffect([limit('1', 10000, 9000)], '1', undefined, 1500)).toEqual({ level: 'over', categoryId: '1', amount: 500 });
    });

    test('takes the tighter of the category and parent limits', () => {
        const items = [limit('1', 10000, 0), limit('2', 20000, 19000)];
        expect(getLimitEffect(items, '1', '2', 500)).toEqual({ level: 'warning', categoryId: '2', amount: 500 });
    });

    test('does not count an edited expense twice', () => {
        expect(getLimitEffect([limit('1', 10000, 4000)], '1', undefined, 3000, 3000)).toEqual({ level: 'ok', categoryId: '1', amount: 6000 });
    });
});
