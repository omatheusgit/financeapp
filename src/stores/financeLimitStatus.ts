import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// Current month status of the category limits, shared by the home dashboard widgets on
// desktop and mobile. The home pages load it with the other overview data, so a refresh,
// pull-to-refresh or a new expense updates it too.
export const useFinanceLimitStatusStore = defineStore('financeLimitStatus', () => {
    const currentMonthItems = ref<CategoryLimitStatusItem[]>([]);
    const loaded = ref<boolean>(false);
    const loadFailed = ref<boolean>(false);

    function loadCurrentMonthStatus(): Promise<CategoryLimitStatusItem[]> {
        const now = new Date();

        return services.getCategoryLimitMonthStatus({ year: now.getFullYear(), month: now.getMonth() + 1 }).then(response => {
            currentMonthItems.value = response.data?.result?.items ?? [];
            loadFailed.value = false;
            return currentMonthItems.value;
        }).catch(error => {
            // A failed limits request must not break the rest of the dashboard.
            logger.warn('failed to load the category limits status for the home dashboard', error);
            currentMonthItems.value = [];
            loadFailed.value = true;
            return currentMonthItems.value;
        }).finally(() => {
            loaded.value = true;
        });
    }

    function resetLimitStatus(): void {
        currentMonthItems.value = [];
        loaded.value = false;
        loadFailed.value = false;
    }

    return {
        currentMonthItems,
        loaded,
        loadFailed,
        loadCurrentMonthStatus,
        resetLimitStatus
    };
});
