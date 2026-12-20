import { describe, expect, it } from 'vitest';

import { OverviewWidgetType, type DesktopOverviewLayout } from '@/core/overview_layout.ts';
import { DEFAULT_DESKTOP_OVERVIEW_LAYOUT } from '@/consts/overview_layout.ts';
import {
    OVERVIEW_WIDGET_DESCRIPTION_KEYS,
    getDesktopOverviewRowCount,
    getDesktopOverviewFitRows,
    willDesktopOverviewScroll
} from '@/lib/overview_widget_help.ts';

function layoutWithRows(rows: number): DesktopOverviewLayout {
    return {
        widgets: [{ id: 'a', type: OverviewWidgetType.SafeToSpend, x: 0, y: 0, w: 4, h: rows, settings: {} }]
    };
}

describe('overview widget help', () => {
    it('has a description key for every widget type', () => {
        for (const type of Object.values(OverviewWidgetType)) {
            expect(OVERVIEW_WIDGET_DESCRIPTION_KEYS[type], type).toBeTruthy();
        }
    });

    it('counts the rows of a layout', () => {
        expect(getDesktopOverviewRowCount({ widgets: [] })).toBe(0);
        expect(getDesktopOverviewRowCount(layoutWithRows(5))).toBe(5);
    });

    it('fits the default layout on a 900px high window', () => {
        expect(willDesktopOverviewScroll(DEFAULT_DESKTOP_OVERVIEW_LAYOUT, 900)).toBe(false);
    });

    it('warns when the layout has more rows than fit', () => {
        const fit = getDesktopOverviewFitRows(900);

        expect(willDesktopOverviewScroll(layoutWithRows(fit), 900)).toBe(false);
        expect(willDesktopOverviewScroll(layoutWithRows(fit + 1), 900)).toBe(true);
    });
});
