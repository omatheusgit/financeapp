import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useAccountsStore } from '@/stores/account.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import type { TypeAndDisplayName } from '@/core/base.ts';
import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';
import { KnownDateTimeFormat } from '@/core/datetime.ts';
import { TimezoneTypeForStatistics } from '@/core/timezone.ts';
import type { TransactionDailyAmountsResponseItem } from '@/models/transaction.ts';

import {
    getCurrentDateTime,
    getTodayLastUnixTime,
    parseDateTimeFromKnownDateTimeFormat
} from '@/lib/datetime.ts';
import {
    type CardUsage,
    type DatedTotals,
    type MonthTotals,
    type WeekdayComparison,
    addDays,
    addMonths,
    compareWeekdays,
    getCardUsage,
    getDailyTotals,
    getDayTotals,
    getMonthlyTotals,
    getWeekday,
    isValidDate,
    trimLeadingEmptyMonths
} from '@/lib/finance_reports.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getExpenseAndIncomeAmountColor } from '@/lib/ui/common.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

/** Months of history loaded once and shared by every report on the page. */
export const REPORTS_HISTORY_MONTHS = 13;
export const REPORTS_CHART_MONTHS = 12;

export function getDateUnixTimeRange(date: string): { minTime: number, maxTime: number } | null {
    const dateTime = parseDateTimeFromKnownDateTimeFormat(date, KnownDateTimeFormat.DefaultDate);

    if (!dateTime) {
        return null;
    }

    const minTime = dateTime.getUnixTime();
    return { minTime, maxTime: minTime + 24 * 60 * 60 - 1 };
}

export interface CardReportItem {
    readonly account: Account;
    readonly limit: BigDecimal;
    readonly usage: CardUsage;
}

export function useReportsPageBase(isDarkMode: () => boolean) {
    const {
        tt,
        getAllWeekDays,
        formatAmountToLocalizedNumeralsWithCurrency,
        formatDateTimeToShortDate,
        formatDateTimeToGregorianLikeLongYearMonth
    } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();
    const accountsStore = useAccountsStore();

    const today = getCurrentDateTime().getGregorianCalendarYearDashMonthDashDay() as string;
    const minDate = addMonths(today.substring(0, 7), -(REPORTS_HISTORY_MONTHS - 1)) + '-01';

    const loading = ref<boolean>(true);
    const dailyAmounts = ref<TransactionDailyAmountsResponseItem[]>([]);
    const weekday = ref<number>(getWeekday(today));
    const weekCount = ref<number>(13);
    const firstDate = ref<string>(today);
    const secondDate = ref<string>(addDays(today, -7 * 13));

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const weekCountOptions = computed<TypeAndDisplayName[]>(() => [
        { type: 4, displayName: tt('Last 4 weeks') },
        { type: 8, displayName: tt('Last 8 weeks') },
        { type: 13, displayName: tt('Last 13 weeks') },
        { type: 26, displayName: tt('Last 26 weeks') },
        { type: 52, displayName: tt('Last 52 weeks') }
    ]);

    const weekdayOptions = computed<TypeAndDisplayName[]>(() => getAllWeekDays(userStore.currentUserFirstDayOfWeek));
    const weekdayName = computed<string>(() => weekdayOptions.value.find(item => item.type === weekday.value)?.displayName ?? '');

    const amountColors = computed(() => getExpenseAndIncomeAmountColor(userStore.currentUserExpenseAmountColor, userStore.currentUserIncomeAmountColor, isDarkMode()));

    const dailyTotals = computed(() => getDailyTotals(dailyAmounts.value, defaultCurrency.value,
        (amount, from, to) => exchangeRatesStore.getExchangedAmount(amount, from, to)));

    const weekdayComparison = computed<WeekdayComparison>(() => compareWeekdays(dailyTotals.value, today, weekday.value, weekCount.value));

    const firstDayTotals = computed<DatedTotals | null>(() => isValidDate(firstDate.value) ? getDayTotals(dailyTotals.value, firstDate.value) : null);
    const secondDayTotals = computed<DatedTotals | null>(() => isValidDate(secondDate.value) ? getDayTotals(dailyTotals.value, secondDate.value) : null);

    const dayAgainstDayText = computed<string>(() => {
        const first = firstDayTotals.value;
        const second = secondDayTotals.value;

        if (!first || !second) {
            return '';
        }

        const difference = first.expense.subtract(second.expense);

        if (difference.isZero()) {
            return tt('You spent the same on both days.');
        }

        const values = {
            amount: formatAmount(difference.abs()),
            first: formatDate(first.date),
            second: formatDate(second.date)
        };

        return difference.isPositive() ? tt('format.misc.spentMoreOnFirstDay', values) : tt('format.misc.spentLessOnFirstDay', values);
    });

    const monthlyTotals = computed<MonthTotals[]>(() => trimLeadingEmptyMonths(getMonthlyTotals(dailyTotals.value, today, REPORTS_CHART_MONTHS)));

    const cards = computed<CardReportItem[]>(() => accountsStore.allPlainAccounts
        .filter(account => account.category === AccountCategory.CreditCard.type && !account.hidden)
        .map(account => {
            const limit = parseBigDecimal(account.creditCardLimit || '0');
            return { account, limit, usage: getCardUsage(parseBigDecimal(account.balance || '0'), limit) };
        }));

    function formatAmount(value: BigDecimal, currency?: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(value, currency || defaultCurrency.value);
    }

    function formatChange(percent: number | null): string {
        if (percent === null) {
            return '-';
        }

        return `${percent > 0 ? '+' : ''}${percent.toLocaleString(undefined, { maximumFractionDigits: 1 })}%`;
    }

    function formatDate(date: string): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(date, KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToShortDate(dateTime) : date;
    }

    function formatDateWithWeekday(date: string): string {
        const name = weekdayOptions.value.find(item => item.type === getWeekday(date))?.displayName ?? '';
        return name ? `${name}, ${formatDate(date)}` : formatDate(date);
    }

    function formatMonth(month: string): string {
        const dateTime = parseDateTimeFromKnownDateTimeFormat(month + '-01', KnownDateTimeFormat.DefaultDate);
        return dateTime ? formatDateTimeToGregorianLikeLongYearMonth(dateTime) : month;
    }

    function loadData(): Promise<void> {
        const startRange = getDateUnixTimeRange(minDate);

        loading.value = true;

        const accountsPromise = accountsStore.loadAllAccounts({ force: false });

        return services.getTransactionDailyAmounts({
            startTime: startRange ? startRange.minTime : 0,
            endTime: getTodayLastUnixTime(),
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeAccountIds: [],
            excludeCategoryIds: [],
            tagFilter: ''
        }).then(response => {
            const data = response.data;

            if (!data || !data.success || !data.result) {
                throw { message: 'Unable to retrieve transaction overview' };
            }

            dailyAmounts.value = data.result;
            return accountsPromise;
        }).then(() => undefined).catch(error => {
            logger.error('failed to load reports data', error);

            if (error.response && error.response.data && error.response.data.errorMessage) {
                throw { error: error.response.data };
            }

            throw error;
        }).finally(() => {
            loading.value = false;
        });
    }

    // keep "day against day" on the same weekday as the selected one when the user switches weekdays
    watch(weekday, value => {
        const offset = (getWeekday(today) - value + 7) % 7;
        firstDate.value = addDays(today, -offset);
        secondDate.value = addDays(firstDate.value, -7 * 13);
    });

    return {
        // states
        loading,
        today,
        minDate,
        weekday,
        weekCount,
        firstDate,
        secondDate,
        // computed states
        weekCountOptions,
        weekdayOptions,
        weekdayName,
        amountColors,
        weekdayComparison,
        firstDayTotals,
        secondDayTotals,
        dayAgainstDayText,
        monthlyTotals,
        cards,
        // functions
        formatAmount,
        formatChange,
        formatDate,
        formatDateWithWeekday,
        formatMonth,
        loadData
    };
}
