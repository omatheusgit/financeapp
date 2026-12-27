import { describe, expect, it } from 'vitest';

import { getCompanionAlert, getCompanionArea } from '../companion.ts';

describe('getCompanionArea', () => {
    it('gives each area its assistant', () => {
        expect(getCompanionArea('/')?.character).toBe('coin');
        expect(getCompanionArea('/finance/bills?tab=paid')?.character).toBe('box');
        expect(getCompanionArea('/finance/goals/')?.character).toBe('piggy');
        expect(getCompanionArea('/finance/installments')?.character).toBe('card');
        expect(getCompanionArea('/finance/trips')?.character).toBe('piggy');
    });

    it('stays out of login, forms, security and data', () => {
        for (const path of ['/login', '/unlock', '/transaction/add', '/account/edit', '/settings/user/security', '/user/data/management']) {
            expect(getCompanionArea(path)).toBeNull();
        }
    });
});

describe('getCompanionAlert', () => {
    const home = getCompanionArea('/')!;
    const limits = getCompanionArea('/finance/limits')!;

    it('asks for attention on neutral with a reason', () => {
        const daily = { mood: 'neutral', reason: { kind: 'limits_over', count: 1 }, insights: [] } as const;

        expect(getCompanionAlert({ ...daily, insights: [] }, home)?.kind).toBe('limits_over');
        expect(getCompanionAlert({ ...daily, insights: [] }, limits)?.kind).toBe('limits_over');
    });

    it('only talks about its own area and only about problems', () => {
        expect(getCompanionAlert({ mood: 'worried', reason: { kind: 'overdue_bills', count: 2 }, insights: [] }, limits)).toBeNull();
        expect(getCompanionAlert({ mood: 'great', reason: { kind: 'goal_reached', count: 1 }, insights: [] }, home)).toBeNull();
        expect(getCompanionAlert(null, home)).toBeNull();
    });
});
