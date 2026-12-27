// The guided tour of the first login (issues #421 and #422). A new function joins it with one
// entry below, the same `data-tour` value on the element and its text in the locales
// (docs/domain/screen-help.md). The tour only points at the home and the navigation.

// Raise it only when the tour changes enough to be worth recording again.
export const TOUR_VERSION = 1;

export type TourPlatform = 'desktop' | 'mobile';
export type TourOutcome = 'completed' | 'dismissed';

export interface TourStep {
    // `data-tour` values of the elements to highlight together; a step with none on screen is skipped
    targets: readonly string[];
    // locale key
    text: string;
}

export const TOUR_STEPS: Record<TourPlatform, readonly TourStep[]> = {
    desktop: [
        { targets: ['safe-to-spend'], text: 'tour.step.safeToSpend' },
        { targets: ['add'], text: 'tour.step.add' },
        { targets: ['menu-transactions'], text: 'tour.step.movements' },
        { targets: ['menu-bills'], text: 'tour.step.bills' },
        { targets: ['menu-limits', 'menu-goals'], text: 'tour.step.targets' }
    ],
    mobile: [
        { targets: ['safe-to-spend'], text: 'tour.step.safeToSpend' },
        { targets: ['add'], text: 'tour.step.add' },
        { targets: ['tab-movements'], text: 'tour.step.movements' },
        { targets: ['tab-plan'], text: 'tour.step.plan' },
        { targets: ['tab-more'], text: 'tour.step.more' }
    ]
};

export const TOUR_END_TEXT: Record<TourPlatform, string> = {
    desktop: 'tour.end',
    mobile: 'tour.endMobile'
};

export interface TourRect {
    top: number;
    left: number;
    width: number;
    height: number;
}

export interface TourSize {
    width: number;
    height: number;
}

export interface TourPlacement {
    // a sheet takes the whole width, at the top or the bottom of the screen
    sheet: 'top' | 'bottom' | null;
    top: number;
    left: number;
}

// Screens shorter than this always get the sheet.
export const TOUR_SHORT_SCREEN = 600;

const GAP = 12;

export function unionRect(rects: readonly TourRect[]): TourRect | null {
    if (!rects.length) {
        return null;
    }

    const top = Math.min(...rects.map(rect => rect.top));
    const left = Math.min(...rects.map(rect => rect.left));
    const bottom = Math.max(...rects.map(rect => rect.top + rect.height));
    const right = Math.max(...rects.map(rect => rect.left + rect.width));

    return { top, left, width: right - left, height: bottom - top };
}

// Where the card goes so that it never covers the highlighted element: below, above, to the
// right or to the left of it, else a sheet on the far side of the screen.
export function placeTourCard(target: TourRect, card: TourSize, viewport: TourSize): TourPlacement {
    const clamp = (value: number, max: number): number => Math.max(GAP, Math.min(value, max - GAP));
    const centeredLeft = clamp(target.left + target.width / 2 - card.width / 2, viewport.width - card.width);
    const centeredTop = clamp(target.top + target.height / 2 - card.height / 2, viewport.height - card.height);
    const bottom = target.top + target.height;
    const right = target.left + target.width;

    if (viewport.height >= TOUR_SHORT_SCREEN) {
        const fitsBeside = right + GAP + card.width + GAP <= viewport.width;

        // the side menu reads better with the card next to it
        if (fitsBeside && right < viewport.width / 3 && viewport.width >= 960) {
            return { sheet: null, top: centeredTop, left: right + GAP };
        }

        if (bottom + GAP + card.height + GAP <= viewport.height) {
            return { sheet: null, top: bottom + GAP, left: centeredLeft };
        }

        if (target.top - GAP - card.height >= GAP) {
            return { sheet: null, top: target.top - GAP - card.height, left: centeredLeft };
        }

        if (fitsBeside) {
            return { sheet: null, top: centeredTop, left: right + GAP };
        }

        if (target.left - GAP - card.width >= GAP) {
            return { sheet: null, top: centeredTop, left: target.left - GAP - card.width };
        }
    }

    const sheet = target.top + target.height / 2 > viewport.height / 2 ? 'top' : 'bottom';
    return { sheet, top: 0, left: 0 };
}
