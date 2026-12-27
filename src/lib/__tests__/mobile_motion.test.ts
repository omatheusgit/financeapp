import { describe, expect, test } from 'vitest';

import { getSlideDirection } from '@/lib/ui/mobile_motion.ts';

describe('getSlideDirection', () => {
    test('follows the order of the bottom bar', () => {
        expect(getSlideDirection('/', '/finance/goals')).toBe('forward');
        expect(getSlideDirection('/finance/savings', '/settings')).toBe('forward');
        expect(getSlideDirection('/settings', '/transaction/list')).toBe('back');
    });

    test('follows the order of the tabs of a section, with their phone address', () => {
        expect(getSlideDirection('/transaction/list', '/finance/review')).toBe('forward');
        expect(getSlideDirection('/statistic/transaction', '/finance/reports')).toBe('back');
    });

    test('keeps the usual transition anywhere else', () => {
        expect(getSlideDirection('/', '/transaction/add')).toBeNull();
        expect(getSlideDirection('/finance', '/finance')).toBeNull();
        expect(getSlideDirection(undefined, '/')).toBeNull();
    });
});
