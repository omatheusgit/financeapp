import { describe, expect, it, test } from 'vitest';

import { getCompanionAlert, getCompanionArea, placeSpot, setScreenLines, takeScreenLine } from '../companion.ts';

describe('getCompanionArea', () => {
    it('gives each area its assistant', () => {
        expect(getCompanionArea('/')?.character).toBe('coin');
        expect(getCompanionArea('/finance/bills?tab=paid')?.character).toBe('box');
        expect(getCompanionArea('/finance/goals/')?.character).toBe('piggy');
        expect(getCompanionArea('/finance/installments')?.character).toBe('card');
        expect(getCompanionArea('/finance/trips')?.character).toBe('piggy');
        expect(getCompanionArea('/finance/investments?pageType=1')?.character).toBe('sprout');
    });

    it('stays out of login, forms, security and data', () => {
        for (const path of ['/login', '/unlock', '/transaction/add', '/account/edit', '/settings/user/security', '/user/data/management']) {
            expect(getCompanionArea(path)).toBeNull();
        }
    });
});

describe('takeScreenLine', () => {
    it('says the lines of the screen one after the other, and nothing without them', () => {
        setScreenLines('/finance/investments', ['um', 'dois']);

        expect([1, 2, 3].map(() => takeScreenLine('/finance/investments?pageType=1'))).toEqual(['um', 'dois', 'um']);
        expect(takeScreenLine('/finance/limits')).toBe('');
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

describe('placeSpot', () => {
    const screen = { width: 390, height: 844, bar: 80 };

    test('leaves it where it was dragged', () => {
        expect(placeSpot({ x: 40, lift: 300 }, screen, 48)).toEqual({ x: 40, bottom: 380 });
    });

    test('keeps it on the screen and above the bottom bar', () => {
        expect(placeSpot({ x: -50, lift: -200 }, screen, 48)).toEqual({ x: 4, bottom: 88 });
        expect(placeSpot({ x: 999, lift: 999 }, screen, 48)).toEqual({ x: 338, bottom: 732 });
    });

    test('lifts it off the "+" in the middle of the bar', () => {
        expect(placeSpot({ x: 171, lift: 8 }, screen, 48)).toEqual({ x: 171, bottom: 104 });
    });
});
