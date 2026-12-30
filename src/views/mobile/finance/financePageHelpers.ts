// Small helpers shared by the mobile finance pages (installments, bills, limits, goals).

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { type LoanUi, useLoanUiFrom } from '@/views/base/finance/loans/ui.ts';

import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime, parseDateTimeFromUnixTimeWithBrowserTimezone, parseDateTimeFromString } from '@/lib/datetime.ts';

export function useMobileFinancePage() {
    const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth, formatDateTimeToShortDate } = useI18n();
    const { showToast } = useI18nUIComponents();

    const userStore = useUserStore();
    const accountsStore = useAccountsStore();

    const now = new Date();
    const year = ref<number>(now.getFullYear());
    const month = ref<number>(now.getMonth() + 1);

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);
    const isCurrentMonth = computed<boolean>(() => year.value === now.getFullYear() && month.value === now.getMonth() + 1);
    const monthLabel = computed<string>(() => {
        const unixTime = Math.floor(new Date(year.value, month.value - 1, 1).getTime() / 1000);
        return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
    });

    function shiftMonth(delta: number): void {
        const date = new Date(year.value, month.value - 1 + delta, 1);
        year.value = date.getFullYear();
        month.value = date.getMonth() + 1;
    }

    function currencyOf(accountId?: string | null): string {
        return (accountId && accountsStore.allAccountsMap[accountId]?.currency) || defaultCurrency.value;
    }

    function formatCents(cents: number, currency?: string): string {
        return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency || defaultCurrency.value);
    }

    // App date format and time zone, not the browser's (#65).
    function formatDate(unixTime?: number): string {
        return unixTime ? formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime)) : '';
    }

    // A YYYY-MM-DD calendar date (no time of day), shown as is in the app date format and
    // independent of the browser time zone.
    function formatDateString(date: string): string {
        const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');
        return parsed ? formatDateTimeToShortDate(parsed) : date;
    }

    function getAccountName(accountId?: string | null): string {
        return (accountId && accountsStore.allAccountsMap[accountId]?.name) || '';
    }

    function handleError(error: unknown, fallback: string): void {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean, message?: string, isUpToDate?: boolean };

        // A forced reload rejects when nothing changed, which is not a failure.
        if (e?.processed || e?.isUpToDate) {
            return;
        }

        showToast(e?.response?.data?.errorMessage || fallback);
    }

    return {
        tt,
        showToast,
        year,
        month,
        defaultCurrency,
        isCurrentMonth,
        monthLabel,
        shiftMonth,
        currencyOf,
        formatCents,
        formatDate,
        formatDateString,
        getAccountName,
        handleError
    };
}

// What the shared "Guardar" logic asks of the phone.
export function useMobileSaveUi() {
    const { showConfirm } = useI18nUIComponents();

    return { ...useMobileFinancePage(), showConfirm };
}

// What the shared "Fiado" logic asks of the phone.
export function useMobileLoanUi(): LoanUi {
    return useLoanUiFrom(useMobileSaveUi());
}
