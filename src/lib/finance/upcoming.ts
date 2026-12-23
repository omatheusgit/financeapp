import type { UpcomingItem } from '@/models/finance_forecast.ts';

/** How soon a payment is due, to choose its words and color. */
export type UpcomingUrgency = 'late' | 'today' | 'soon' | 'later' | 'undated';

/** Payments due in up to this many days are highlighted. */
export const UPCOMING_SOON_DAYS = 3;

export function getUpcomingUrgency(item: Pick<UpcomingItem, 'dueUnixTime' | 'daysUntil'>): UpcomingUrgency {
    if (!item.dueUnixTime) {
        return 'undated';
    } else if (item.daysUntil < 0) {
        return 'late';
    } else if (item.daysUntil === 0) {
        return 'today';
    }

    return item.daysUntil <= UPCOMING_SOON_DAYS ? 'soon' : 'later';
}
