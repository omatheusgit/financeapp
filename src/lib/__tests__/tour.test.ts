import { describe, expect, it } from 'vitest';

import { TOUR_END_TEXT, TOUR_PAGES, findTourPage, placeTourCard, tourHole, unionRect, type TourRect } from '../tour.ts';
import en from '../../locales/en.json';
import ptBR from '../../locales/pt_BR.json';

const card = { width: 340, height: 220 };
const desktop = { width: 1366, height: 768 };
const phone = { width: 360, height: 780 };

function overlaps(target: TourRect, top: number, left: number): boolean {
    return left < target.left + target.width && left + card.width > target.left &&
        top < target.top + target.height && top + card.height > target.top;
}

describe('placeTourCard', () => {
    const cases: { name: string, target: TourRect, viewport: typeof desktop }[] = [
        { name: 'block at the top', target: { top: 80, left: 270, width: 400, height: 300 }, viewport: desktop },
        { name: 'side menu entry', target: { top: 250, left: 12, width: 224, height: 90 }, viewport: desktop },
        { name: 'button at the bottom', target: { top: 700, left: 1200, width: 140, height: 40 }, viewport: desktop },
        { name: 'tab of the bottom bar', target: { top: 720, left: 80, width: 80, height: 50 }, viewport: phone }
    ];

    for (const item of cases) {
        it(`does not cover the target: ${item.name}`, () => {
            const place = placeTourCard(item.target, card, item.viewport);

            expect(place.sheet).toBeNull();
            expect(overlaps(item.target, place.top, place.left)).toBe(false);
            expect(place.left).toBeGreaterThanOrEqual(0);
            expect(place.left + card.width).toBeLessThanOrEqual(item.viewport.width);
            expect(place.top + card.height).toBeLessThanOrEqual(item.viewport.height);
        });
    }

    it('turns into a sheet away from the target on a short screen', () => {
        const short = { width: 844, height: 390 };

        expect(placeTourCard({ top: 20, left: 20, width: 200, height: 80 }, card, short).sheet).toBe('bottom');
        expect(placeTourCard({ top: 320, left: 20, width: 200, height: 60 }, card, short).sheet).toBe('top');
    });
});

describe('unionRect', () => {
    it('covers every element of a step', () => {
        expect(unionRect([{ top: 10, left: 5, width: 100, height: 20 }, { top: 40, left: 0, width: 50, height: 20 }]))
            .toEqual({ top: 10, left: 0, width: 105, height: 50 });
        expect(unionRect([])).toBeNull();
    });
});

describe('tourHole', () => {
    it('frames the element with some room around it', () => {
        expect(tourHole({ top: 100, left: 50, width: 40, height: 20 }, { width: 360, height: 780 }))
            .toEqual({ top: 94, left: 44, width: 52, height: 32 });
    });

    it('stays inside the screen for a full-width element or one at the bottom', () => {
        expect(tourHole({ top: 740, left: 0, width: 360, height: 40 }, { width: 360, height: 780 }))
            .toEqual({ top: 734, left: 2, width: 356, height: 44 });
    });
});

describe('tour texts', () => {
    it('exist in both languages', () => {
        for (const platform of ['desktop', 'mobile'] as const) {
            for (const key of [...TOUR_PAGES[platform].flatMap(page => page.steps.map(step => step.text)), TOUR_END_TEXT[platform]]) {
                for (const locale of [en, ptBR]) {
                    const value = key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], locale);
                    expect(value, key).toBeTypeOf('string');
                }
            }
        }
    });
});

describe('tour pages', () => {
    it('are unique, start at the home and fit what the server stores', () => {
        for (const pages of Object.values(TOUR_PAGES)) {
            const keys = pages.map(page => page.key);

            expect(keys[0]).toBe('home');
            expect(new Set(keys).size).toBe(keys.length);
            expect(keys.length).toBeLessThanOrEqual(40);

            for (const key of keys) {
                expect(key).toMatch(/^[a-z][a-z-]{0,23}$/);
            }
        }
    });

    it('are found by the current address', () => {
        expect(findTourPage('desktop', '/finance/bills')?.key).toBe('bills');
        expect(findTourPage('desktop', '/finance/bills/')?.key).toBe('bills');
        expect(findTourPage('desktop', '/')?.key).toBe('home');
        expect(findTourPage('desktop', '/login')).toBeUndefined();
    });
});
