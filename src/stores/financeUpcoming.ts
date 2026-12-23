import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { UpcomingItem } from '@/models/finance_forecast.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// "Contas a vencer": the late payments and the ones of the next days, loaded with the dashboard.
export const useFinanceUpcomingStore = defineStore('financeUpcoming', () => {
    const items = ref<UpcomingItem[]>([]);
    const loaded = ref<boolean>(false);
    const loadFailed = ref<boolean>(false);

    function loadUpcoming(): Promise<UpcomingItem[]> {
        return services.getUpcomingPayments().then(response => {
            const result = response.data?.result;
            items.value = result?.items ?? [];
            loadFailed.value = !result;
            return items.value;
        }).catch(error => {
            // A failed list must not break the rest of the dashboard.
            logger.warn('failed to load the upcoming payments for the home dashboard', error);
            items.value = [];
            loadFailed.value = true;
            return items.value;
        }).finally(() => {
            loaded.value = true;
        });
    }

    function resetUpcoming(): void {
        items.value = [];
        loaded.value = false;
        loadFailed.value = false;
    }

    return {
        items,
        loaded,
        loadFailed,
        loadUpcoming,
        resetUpcoming
    };
});
