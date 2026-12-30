// What the shared "Guardar" logic asks of the computer.
import { computed, type Ref, type ShallowRef, type WritableComputedRef } from 'vue';

import type ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import type { SaveUi } from '@/views/base/finance/save/ui.ts';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime, parseDateTimeFromString } from '@/lib/datetime.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';

export function useDesktopSaveUi(confirmDialog?: Readonly<ShallowRef<InstanceType<typeof ConfirmDialog> | null>>): SaveUi {
    const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();
    const userStore = useUserStore();
    const accountsStore = useAccountsStore();
    const desktopPageStore = useDesktopPageStore();

    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    return {
        tt,
        defaultCurrency,
        showToast: message => desktopPageStore.addToast(message),
        showConfirm: (message, confirmed) => {
            // cancelling rejects the promise, which is not a failure
            confirmDialog?.value?.open(message).then(confirmed, () => {});
        },
        handleError: (error, fallback) => {
            const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean, isUpToDate?: boolean };

            // A forced reload rejects when nothing changed, which is not a failure.
            if (e?.isUpToDate) {
                return;
            }

            if (e?.response?.data?.errorMessage) {
                desktopPageStore.addErrorToast({ error: e.response.data as never });
            } else if (!e?.processed) {
                desktopPageStore.addErrorToast(fallback);
            }
        },
        formatCents: (cents, currency) => formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency || defaultCurrency.value),
        // App date format and time zone, not the browser's (#65).
        formatDate: unixTime => unixTime ? formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime)) : '',
        formatDateString: date => {
            const parsed = parseDateTimeFromString(date, 'YYYY-MM-DD');
            return parsed ? formatDateTimeToShortDate(parsed) : date;
        },
        getAccountName: accountId => (accountId && accountsStore.allAccountsMap[accountId]?.name) || ''
    };
}

// The shared forms keep amounts as typed text; the computer's amount field works in centavos.
export function useCentsModel(text: Ref<string>): WritableComputedRef<number> {
    return computed<number>({
        get: () => parseAmountTextToCents(text.value) ?? 0,
        set: cents => {
            text.value = (cents / 100).toFixed(2).replace('.', ',');
        }
    });
}
