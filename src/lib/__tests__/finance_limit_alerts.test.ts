import { describe, expect, test } from 'vitest';

import { getLimitAlertLevel, pickNewLimitAlerts } from '@/lib/finance_limit_alerts.ts';
import type { CategoryLimitLevel, CategoryLimitStatusItem } from '@/models/finance_limit.ts';

describe('getLimitAlertLevel', () => {
    test.each([
        [50, 'ok', null],
        [79.9, 'ok', null],
        [80, 'warning', 'warning'],
        [99.9, 'warning', 'warning'],
        [100, 'warning', 'exceeded'],
        [120, 'over', 'exceeded']
    ] as const)('%f%% (%s) is %s', (percent, level, want) => {
        expect(getLimitAlertLevel({ percent, level })).toBe(want);
    });
});

describe('pickNewLimitAlerts', () => {
    function item(categoryId: string, level: CategoryLimitLevel, percent: number): CategoryLimitStatusItem {
        return { limitId: categoryId, categoryId, parentCategoryId: '0', validFromYear: 2026, validFromMonth: 12, limit: 10000, spent: percent * 100, remaining: 10000 - percent * 100, percent, level };
    }

    test('alerts once per category, month and level', () => {
        const items = [item('1', 'warning', 85), item('2', 'over', 130), item('3', 'ok', 20)];
        const first = pickNewLimitAlerts(items, 2026, 12, []);
        expect(first.alerts.map(a => [a.categoryId, a.level])).toEqual([['1', 'warning'], ['2', 'exceeded']]);

        const second = pickNewLimitAlerts(items, 2026, 12, first.shown);
        expect(second.alerts).toEqual([]);
    });

    test('a warned category alerts again when it crosses 100%', () => {
        const first = pickNewLimitAlerts([item('1', 'warning', 85)], 2026, 12, []);
        const second = pickNewLimitAlerts([item('1', 'over', 110)], 2026, 12, first.shown);
        expect(second.alerts.map(a => [a.categoryId, a.level])).toEqual([['1', 'exceeded']]);
    });

    test('no warning toast after exceeded was shown for the month', () => {
        const first = pickNewLimitAlerts([item('1', 'over', 110)], 2026, 12, []);
        const back = pickNewLimitAlerts([item('1', 'warning', 90)], 2026, 12, first.shown);
        expect(back.alerts).toEqual([]);
        expect(back.shown).toContain('1:2026-12:warning');

        const again = pickNewLimitAlerts([item('1', 'over', 120)], 2026, 12, back.shown);
        expect(again.alerts).toEqual([]);
    });

    test('a new month alerts again and drops the old keys', () => {
        const first = pickNewLimitAlerts([item('1', 'over', 110)], 2026, 12, []);
        const next = pickNewLimitAlerts([item('1', 'over', 110)], 2027, 1, first.shown);
        expect(next.alerts).toHaveLength(1);
        expect(next.shown).toEqual(['1:2027-01:exceeded']);
    });
});
