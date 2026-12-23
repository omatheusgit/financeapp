// Pure helpers for the trips pages. Business rules live in pkg/finance/trips.

import type { TripResponse, TripSaveRequest, TripSummaryResponse } from '@/models/finance_trip.ts';

export type TripPhase = 'upcoming' | 'ongoing' | 'ended';
export type TripLevel = 'ok' | 'warning' | 'over';

export interface TripForm {
    id: string;
    name: string;
    startDate: string;
    endDate: string;
    budget: number; // centavos
}

export function getDateInputValue(date: Date): string {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

export function getTripPhase(trip: TripResponse, today: string): TripPhase {
    if (today < trip.startDate) {
        return 'upcoming';
    }

    return today > trip.endDate ? 'ended' : 'ongoing';
}

export function getTripPercent(trip: TripSummaryResponse): number {
    return trip.budget > 0 ? trip.spent * 100 / trip.budget : 0;
}

// Same thresholds as the category limits: amber from 80%, red over 100%.
export function getTripLevel(trip: TripSummaryResponse): TripLevel {
    if (trip.spent > trip.budget) {
        return 'over';
    }

    return getTripPercent(trip) >= 80 ? 'warning' : 'ok';
}

export function newTripForm(trip?: TripResponse, now: Date = new Date()): TripForm {
    return {
        id: trip?.id ?? '',
        name: trip?.name ?? '',
        startDate: trip?.startDate ?? getDateInputValue(now),
        endDate: trip?.endDate ?? getDateInputValue(now),
        budget: trip?.budget ?? 0
    };
}

// Returns null while the form is incomplete or invalid.
export function toTripSaveRequest(form: TripForm, maxAmount: number): TripSaveRequest | null {
    const name = form.name.trim();

    if (!name || name.length > 64 || !form.startDate || !form.endDate || form.endDate < form.startDate
        || !Number.isInteger(form.budget) || form.budget < 1 || form.budget > maxAmount) {
        return null;
    }

    return {
        id: form.id || undefined,
        name: name,
        startDate: form.startDate,
        endDate: form.endDate,
        budget: form.budget
    };
}
