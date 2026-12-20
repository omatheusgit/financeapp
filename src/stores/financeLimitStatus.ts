import { ref } from 'vue';
import { defineStore } from 'pinia';

import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import { type LimitAlert, pickNewLimitAlerts } from '@/lib/finance_limit_alerts.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// Current month status of the category limits, shared by the home dashboard widgets on
// desktop and mobile. The home pages load it with the other overview data, so a refresh,
// pull-to-refresh or a new expense updates it too.
const SHOWN_ALERTS_STORAGE_KEY = 'financeapp_shown_limit_alerts';

function readShownAlerts(): string[] {
    try {
        const parsed = JSON.parse(localStorage.getItem(SHOWN_ALERTS_STORAGE_KEY) || '[]');
        return Array.isArray(parsed) ? parsed.filter(key => typeof key === 'string') : [];
    } catch {
        return [];
    }
}

function writeShownAlerts(shown: string[]): void {
    try {
        localStorage.setItem(SHOWN_ALERTS_STORAGE_KEY, JSON.stringify(shown));
    } catch {
        // Storage can be full or blocked; the alert may then show again, which is harmless.
    }
}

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

    // Limits that crossed 80% or 100% and were not announced yet in this month. Calling it
    // marks them as shown, so each (category, month, level) is announced once per device.
    function consumeNewAlerts(): LimitAlert[] {
        if (!loaded.value || loadFailed.value) {
            return [];
        }

        const now = new Date();
        const result = pickNewLimitAlerts(currentMonthItems.value, now.getFullYear(), now.getMonth() + 1, readShownAlerts());
        writeShownAlerts(result.shown);

        return result.alerts;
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
        consumeNewAlerts,
        resetLimitStatus
    };
});
