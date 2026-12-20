import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { SafeToSpendResponse } from '@/models/finance_forecast.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// "Quanto sobra no mês": what is left after the bills and card statements still to pay,
// shown on the home dashboard on desktop and mobile. Loaded with the other overview data.
export const useFinanceSafeToSpendStore = defineStore('financeSafeToSpend', () => {
    const forecast = ref<SafeToSpendResponse | null>(null);
    const loaded = ref<boolean>(false);
    const loadFailed = ref<boolean>(false);

    function loadSafeToSpend(): Promise<SafeToSpendResponse | null> {
        return services.getSafeToSpend().then(response => {
            forecast.value = response.data?.result ?? null;
            loadFailed.value = !forecast.value;
            return forecast.value;
        }).catch(error => {
            // A failed forecast must not break the rest of the dashboard.
            logger.warn('failed to load the safe to spend forecast for the home dashboard', error);
            forecast.value = null;
            loadFailed.value = true;
            return null;
        }).finally(() => {
            loaded.value = true;
        });
    }

    function resetSafeToSpend(): void {
        forecast.value = null;
        loaded.value = false;
        loadFailed.value = false;
    }

    return {
        forecast,
        loaded,
        loadFailed,
        loadSafeToSpend,
        resetSafeToSpend
    };
});
