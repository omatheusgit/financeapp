import { describe, expect, test } from 'vitest';

import { buildSaveList, getJarTotal, getJarUse, getPlaceShares, isAmountWithoutPlace, isSpendableCategory } from '../save.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

function goal(id: string, fields: Partial<GoalResponse> & { source?: 'jar' | 'noted' } = {}): GoalResponse {
    const { source, ...rest } = fields;

    return {
        id, name: `meta ${id}`, status: 'active', accountId: '0', targetUnixTime: 0, places: [],
        progress: { source: source ?? 'noted' }, ...rest
    } as unknown as GoalResponse;
}

function box(accountId: string, expected: number, currency = 'BRL'): SavingsBoxResponse {
    return { accountId, expected, currency } as unknown as SavingsBoxResponse;
}

describe('save list', () => {
    test('a goal that owns a box and the box are one card', () => {
        const list = buildSaveList([goal('1', { source: 'jar', accountId: '10' })], [box('10', 500), box('11', 300)]);

        expect(list.items.map(item => item.key)).toEqual(['goal-1', 'jar-11']);
        expect(list.items[0]).toMatchObject({ kind: 'goal', box: { accountId: '10' } });
    });

    test('goals by date, then boxes; done apart and archived left out', () => {
        const list = buildSaveList([
            goal('1'), goal('2', { targetUnixTime: 200 }), goal('3', { targetUnixTime: 100 }),
            goal('4', { status: 'done' }), goal('5', { status: 'archived' })
        ], [box('10', 1)]);

        expect(list.items.map(item => item.key)).toEqual(['goal-3', 'goal-2', 'goal-1', 'jar-10']);
        expect(list.done.map(item => item.id)).toEqual(['4']);
    });

    test('a shared box keeps its card with what each goal noted', () => {
        const goals = [
            goal('1', { accountId: '10', places: [{ accountId: '10', amount: 100 }] }),
            goal('2', { accountId: '10', places: [{ accountId: '10', amount: 200 }] })
        ];
        const list = buildSaveList(goals, [box('10', 500)]);

        expect(list.items.map(item => item.key)).toEqual(['goal-1', 'goal-2', 'jar-10']);
        expect(getPlaceShares(goals, '10').map(share => share.amount)).toEqual([100, 200]);
    });

    test('the total counts each box once, in one currency', () => {
        expect(getJarTotal([box('10', 500), box('11', 300), box('12', 900, 'USD')], 'BRL')).toBe(800);
    });

    test('tells who holds a box', () => {
        const goals = [goal('1', { source: 'jar', accountId: '10' }), goal('2', { accountId: '11' })];

        expect(getJarUse(goals, '10', '').owner?.id).toBe('1');
        expect(getJarUse(goals, '10', '1')).toEqual({ owner: undefined, shared: false });
        expect(getJarUse(goals, '11', '')).toEqual({ owner: undefined, shared: true });
    });

    test('a pending goal takes no new value', () => {
        expect(isAmountWithoutPlace('pending', 100, 0)).toBe(true);
        expect(isAmountWithoutPlace('pending', 0, 0)).toBe(false);
        expect(isAmountWithoutPlace('pending', 100, 100)).toBe(false);
        expect(isAmountWithoutPlace('account', 100, 0)).toBe(false);
    });

    test('knows which accounts count as money to spend', () => {
        expect([1, 2, 4].every(isSpendableCategory)).toBe(true);
        expect([3, 7, 8].some(isSpendableCategory)).toBe(false);
    });
});
