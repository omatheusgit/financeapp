import { ref } from 'vue';
import { defineStore } from 'pinia';

import { useSettingsStore } from './setting.ts';

import { TimezoneTypeForStatistics } from '@/core/timezone.ts';
import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';

import { objectFieldWithValueToArrayItem } from '@/lib/common.ts';
import {
    getThisMonthFirstUnixTime,
    getTodayLastUnixTime,
    getUnixTimeBeforeUnixTime
} from '@/lib/datetime.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// "Meu mês": what came in and went out each day of this month, and last month up to the same day.
export const useFinanceMonthStore = defineStore('financeMonth', () => {
    const settingsStore = useSettingsStore();

    const thisMonth = ref<TransactionDailyAmountsResponseItem[]>([]);
    const previousMonth = ref<TransactionDailyAmountsResponseItem[]>([]);
    const loaded = ref<boolean>(false);
    const loadFailed = ref<boolean>(false);

    function loadRange(startTime: number, endTime: number): Promise<TransactionDailyAmountsResponseItem[]> {
        return services.getTransactionDailyAmounts({
            startTime,
            endTime,
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeAccountIds: objectFieldWithValueToArrayItem(settingsStore.appSettings.overviewAccountFilterInHomePage, true),
            excludeCategoryIds: objectFieldWithValueToArrayItem(settingsStore.appSettings.overviewTransactionCategoryFilterInHomePage, true),
            tagFilter: settingsStore.appSettings.overviewTransactionTagFilterInHomePage,
            personalView: true,
            excludeThirdParty: true
        }).then(response => {
            if (!response.data?.success || !response.data.result) {
                throw new Error('Unable to retrieve transaction overview');
            }

            return response.data.result;
        });
    }

    function loadMonth(): Promise<void> {
        const start = getThisMonthFirstUnixTime();
        const end = getTodayLastUnixTime();

        return Promise.all([
            loadRange(start, end),
            // the 31st of a month compares with the last day of a shorter previous month
            loadRange(getUnixTimeBeforeUnixTime(start, 1, 'months'), getUnixTimeBeforeUnixTime(end, 1, 'months'))
        ]).then(([current, previous]) => {
            thisMonth.value = current;
            previousMonth.value = previous;
            loadFailed.value = false;
        }).catch(error => {
            // A failed month block must not break the rest of the dashboard.
            logger.warn('failed to load the month summary for the home dashboard', error);
            loadFailed.value = true;
        }).finally(() => {
            loaded.value = true;
        });
    }

    function resetMonth(): void {
        thisMonth.value = [];
        previousMonth.value = [];
        loaded.value = false;
        loadFailed.value = false;
    }

    return {
        thisMonth,
        previousMonth,
        loaded,
        loadFailed,
        loadMonth,
        resetMonth
    };
});
