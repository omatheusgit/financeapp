import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { DailyInsightsResponse } from '@/models/finance_insights.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// "Dica do dia": the mood and up to three tips about what the dashboard does not show (idle goals,
// limits close to the end, days without entries). Loaded with the other overview data.
export const useFinanceInsightsStore = defineStore('financeInsights', () => {
    const daily = ref<DailyInsightsResponse | null>(null);
    const loaded = ref<boolean>(false);
    const loadFailed = ref<boolean>(false);

    function loadDailyInsights(): Promise<DailyInsightsResponse | null> {
        return services.getDailyInsights().then(response => {
            daily.value = response.data?.result ?? null;
            loadFailed.value = !daily.value;
            return daily.value;
        }).catch(error => {
            // Failed tips must not break the rest of the dashboard.
            logger.warn('failed to load the daily insights for the home dashboard', error);
            daily.value = null;
            loadFailed.value = true;
            return null;
        }).finally(() => {
            loaded.value = true;
        });
    }

    function resetDailyInsights(): void {
        daily.value = null;
        loaded.value = false;
        loadFailed.value = false;
    }

    return {
        daily,
        loaded,
        loadFailed,
        loadDailyInsights,
        resetDailyInsights
    };
});
