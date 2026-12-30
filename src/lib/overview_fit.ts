// Sizes of the desktop dashboard rows and how many list items fit in one, so nothing is cut.

import { type ComputedRef, type InjectionKey, type Ref, computed, inject, ref } from 'vue';

export const OVERVIEW_ROW_MIN_HEIGHT: number = 288;
export const OVERVIEW_ROW_MAX_HEIGHT: number = 420;
export const OVERVIEW_GAP: number = 16;
// how far below the minimum a row may go to make room for a notice above the grid
export const OVERVIEW_ROW_MAX_SHRINK: number = 36;

// Around the rows: top bar (64), page margins (32), daily strip (40) and the two gaps (32).
const PAGE_CHROME_HEIGHT: number = 168;

/**
 * Height of every row, so two rows fill the window without scrolling. reservedHeight is what else
 * is above the grid (the Fiado reminder): the two rows share it, a little under their minimum if
 * that keeps them on screen. A window too short for that scrolls anyway, so nothing is squeezed.
 */
export function getOverviewRowHeight(viewportHeight: number, reservedHeight: number = 0): number {
    const height = Math.floor((viewportHeight - PAGE_CHROME_HEIGHT - reservedHeight) / 2);
    const minHeight = reservedHeight && height >= OVERVIEW_ROW_MIN_HEIGHT - OVERVIEW_ROW_MAX_SHRINK ? Math.min(OVERVIEW_ROW_MIN_HEIGHT, height) : OVERVIEW_ROW_MIN_HEIGHT;
    return Math.max(minHeight, Math.min(OVERVIEW_ROW_MAX_HEIGHT, height));
}

/** How many whole items of itemHeight fit in a block, after its title (and any fixed text). */
export function getOverviewItemLimit(rowHeight: number, itemHeight: number, headerHeight: number, wanted: number): number {
    return Math.max(1, Math.min(wanted, Math.floor((rowHeight - headerHeight) / itemHeight)));
}

export const OVERVIEW_ROW_HEIGHT_KEY: InjectionKey<Ref<number>> = Symbol('overviewRowHeight');

/** The number of items a list block of the dashboard shows: the ones wanted, as long as they fit whole. */
export function useOverviewItemLimit(wanted: () => number, itemHeight: number, headerHeight: number): ComputedRef<number> {
    const rowHeight = inject(OVERVIEW_ROW_HEIGHT_KEY, ref(OVERVIEW_ROW_MAX_HEIGHT));
    return computed<number>(() => getOverviewItemLimit(rowHeight.value, itemHeight, headerHeight, wanted()));
}
