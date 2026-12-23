import { describe, expect, it } from 'vitest';

import { getTripLevel, getTripPhase, newTripForm, toTripSaveRequest } from '@/lib/finance_trips.ts';
import type { TripSummaryResponse } from '@/models/finance_trip.ts';

const trip: TripSummaryResponse = {
    id: '1', name: 'Praia', startDate: '2027-01-10', endDate: '2027-01-20', budget: 100000, tagId: '2',
    spent: 0, count: 0, otherCurrencyExcluded: false
};

describe('finance trips', () => {
    it('places a trip in time, both ends included', () => {
        expect(getTripPhase(trip, '2027-01-09')).toBe('upcoming');
        expect(getTripPhase(trip, '2027-01-10')).toBe('ongoing');
        expect(getTripPhase(trip, '2027-01-20')).toBe('ongoing');
        expect(getTripPhase(trip, '2027-01-21')).toBe('ended');
    });

    it('warns from 80% and only goes over above the budget', () => {
        expect(getTripLevel({ ...trip, spent: 79999 })).toBe('ok');
        expect(getTripLevel({ ...trip, spent: 100000 })).toBe('warning');
        expect(getTripLevel({ ...trip, spent: 100001 })).toBe('over');
    });

    it('builds a request only from a complete form', () => {
        const form = { ...newTripForm(undefined, new Date(2027, 0, 5)), name: ' Praia ', budget: 100 };
        expect(toTripSaveRequest(form, 1000)).toEqual({ id: undefined, name: 'Praia', startDate: '2027-01-05', endDate: '2027-01-05', budget: 100 });
        expect(toTripSaveRequest({ ...form, endDate: '2027-01-04' }, 1000)).toBeNull();
        expect(toTripSaveRequest({ ...form, budget: 0 }, 1000)).toBeNull();
        expect(toTripSaveRequest({ ...form, name: '  ' }, 1000)).toBeNull();
    });
});
