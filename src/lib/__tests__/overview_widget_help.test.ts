import { describe, expect, it } from 'vitest';

import { OverviewWidgetType } from '@/core/overview_layout.ts';
import { OVERVIEW_WIDGET_DESCRIPTION_KEYS } from '@/lib/overview_widget_help.ts';

describe('overview widget help', () => {
    it('has a description key for every widget type', () => {
        for (const type of Object.values(OverviewWidgetType)) {
            expect(OVERVIEW_WIDGET_DESCRIPTION_KEYS[type], type).toBeTruthy();
        }
    });
});
