import { describe, expect, it } from 'vitest';

import { getUpcomingUrgency } from '@/lib/finance/upcoming.ts';

describe('upcoming payment urgency', () => {
    it('orders from late to later', () => {
        const at = (daysUntil: number) => getUpcomingUrgency({ dueUnixTime: 1, daysUntil });
        expect([at(-3), at(0), at(1), at(3), at(4)]).toEqual(['late', 'today', 'soon', 'soon', 'later']);
    });

    it('has no date for a card without due day', () => {
        expect(getUpcomingUrgency({ dueUnixTime: 0, daysUntil: 0 })).toBe('undated');
    });
});
