import { describe, expect, it } from 'vitest';

import { getOverviewRowHeight, getOverviewItemLimit } from '@/lib/overview_fit.ts';

describe('overview fit', () => {
    it('keeps the row height between the bounds of the design', () => {
        expect(getOverviewRowHeight(600)).toBe(288);
        expect(getOverviewRowHeight(768)).toBe(300);
        expect(getOverviewRowHeight(900)).toBe(366);
        expect(getOverviewRowHeight(1400)).toBe(420);
    });

    it('takes what is above the grid off the two rows, a little under the minimum if it keeps them on screen', () => {
        expect(getOverviewRowHeight(1400, 72)).toBe(420);
        expect(getOverviewRowHeight(900, 72)).toBe(330);
        expect(getOverviewRowHeight(768, 72)).toBe(264);
        // too short to fit both rows either way: they keep the minimum and the page scrolls
        expect(getOverviewRowHeight(600, 72)).toBe(288);
        expect(getOverviewRowHeight(768, 200)).toBe(288);
    });

    it('never asks for more items than wanted or than fit', () => {
        expect(getOverviewItemLimit(288, 52, 80, 7)).toBeLessThanOrEqual(5);
        expect(getOverviewItemLimit(420, 46, 60, 7)).toBe(7);
        expect(getOverviewItemLimit(420, 46, 60, 3)).toBe(3);
        expect(getOverviewItemLimit(100, 52, 80, 5)).toBe(1);
    });
});
