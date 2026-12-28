import { describe, expect, test } from 'vitest';

import { asksRate, asksRedeemRule, canSaveJarFields, emptyJarFields, getJarKind, setJarKind, showsLiquidityDays } from '../save.ts';

describe('savings box questions', () => {
    const maturity = { ...emptyJarFields(), redeemRule: 'maturity' as const, maturityDate: '2027-12-27', liquidityDays: 2 };

    test('a box that does not yield asks nothing about tax or redemption', () => {
        const box = setJarKind(maturity, 'none');

        expect(getJarKind(box)).toBe('none');
        expect(asksRedeemRule(box)).toBe(false);
        expect(showsLiquidityDays(box)).toBe(false);
        expect(box.maturityDate).toBe('');
        expect(canSaveJarFields(box)).toBe(true);
    });

    test('poupança pays out at any time', () => {
        const box = setJarKind(maturity, 'exempt');

        expect(box.redeemRule).toBe('unknown');
        expect(asksRedeemRule(box)).toBe(false);
        expect(showsLiquidityDays(box)).toBe(false);
        expect(asksRate(box)).toBe(false);
    });

    test('a rate typed for another investment does not follow into poupança', () => {
        const box = setJarKind({ ...emptyJarFields(), yieldKind: 'fixed_rate', rate: 'abc' }, 'exempt');

        expect(canSaveJarFields(box)).toBe(true);
    });

    test('days to arrive appear once it is known when the money can leave', () => {
        expect(showsLiquidityDays(emptyJarFields())).toBe(false);
        expect(showsLiquidityDays({ ...emptyJarFields(), redeemRule: 'daily' })).toBe(true);
    });

    test('going back to an investment brings the yield back', () => {
        const box = setJarKind(setJarKind(emptyJarFields(), 'none'), 'lci');

        expect(box.yieldKind).toBe('cdi_percent');
        expect(box.rate).toBe('100');
    });
});
