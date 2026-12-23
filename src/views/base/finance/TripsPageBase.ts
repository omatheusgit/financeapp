import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { TripDetailResponse, TripResponse, TripSaveRequest, TripSummaryResponse } from '@/models/finance_trip.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromString, parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { type TripForm, getDateInputValue, getTripPhase, newTripForm, toTripSaveRequest } from '@/lib/finance_trips.ts';

export function useTripsPageBase() {
    const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals, formatDateTimeToShortDate } = useI18n();

    const userStore = useUserStore();
    const categoriesStore = useTransactionCategoriesStore();
    const tagsStore = useTransactionTagsStore();

    const loading = ref<boolean>(true);
    const submitting = ref<boolean>(false);
    const trips = ref<TripSummaryResponse[]>([]);
    const detail = ref<TripDetailResponse | null>(null);
    const form = ref<TripForm>(newTripForm());
    const showForm = ref<boolean>(false);

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
    const request = computed<TripSaveRequest | null>(() => toTripSaveRequest(form.value, TRANSACTION_MAX_AMOUNT));

    function load(): Promise<void> {
        loading.value = true;

        return Promise.all([
            categoriesStore.loadAllCategories({ force: false }),
            services.getTrips()
        ]).then(([, response]) => {
            trips.value = response.data?.result ?? [];
        }).finally(() => {
            loading.value = false;
        });
    }

    function loadDetail(id: string): Promise<void> {
        return services.getTrip(id).then(response => {
            detail.value = response.data?.result ?? null;
        });
    }

    function openForm(trip?: TripResponse): void {
        form.value = newTripForm(trip);
        showForm.value = true;
    }

    // The trip's tag is created or renamed by the server, so the tag list is loaded again.
    function save(): Promise<unknown> {
        const current = request.value;

        if (!current) {
            return Promise.reject();
        }

        submitting.value = true;

        return services.saveTrip(current).then(() => {
            showForm.value = false;
            return tagsStore.loadAllTags({ force: true }).catch(() => undefined);
        }).finally(() => {
            submitting.value = false;
        });
    }

    function deleteTrip(trip: TripResponse): Promise<unknown> {
        submitting.value = true;

        return services.deleteTrip(trip.id).finally(() => {
            submitting.value = false;
        });
    }

    function formatCents(cents: number, currency?: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency || defaultCurrency.value);
    }

    function formatPercent(percent: number): string {
        return formatPercentToLocalizedNumerals(percent, 0, '<1');
    }

    function formatTime(unixTime: number): string {
        return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
    }

    function formatDateString(date: string): string {
        const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');
        return parsed ? formatDateTimeToShortDate(parsed) : date;
    }

    function getPeriod(trip: TripResponse): string {
        return `${formatDateString(trip.startDate)} – ${formatDateString(trip.endDate)}`;
    }

    function getPhaseName(trip: TripResponse): string {
        const phase = getTripPhase(trip, getDateInputValue(new Date()));
        return tt(phase === 'upcoming' ? 'Upcoming trip' : phase === 'ongoing' ? 'Happening now' : 'Trip ended');
    }

    function getRemainingText(trip: TripSummaryResponse): string {
        const remaining = trip.budget - trip.spent;
        return remaining < 0
            ? tt('format.misc.limitOverBy', { amount: formatCents(-remaining) })
            : tt('format.misc.limitRemaining', { amount: formatCents(remaining) });
    }

    function getCategoryName(categoryId: string): string {
        return categoriesStore.allTransactionCategoriesMap[categoryId]?.name ?? '';
    }

    return {
        tt,
        loading,
        submitting,
        trips,
        detail,
        form,
        showForm,
        request,
        defaultCurrency,
        load,
        loadDetail,
        openForm,
        save,
        deleteTrip,
        formatCents,
        formatPercent,
        formatTime,
        getPeriod,
        getPhaseName,
        getRemainingText,
        getCategoryName
    };
}
