import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';

import type { BigDecimalWithSuffix } from '@/core/numeral.ts';
import type { NetWorthLocked } from '@/models/finance_networth.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { sumLockedAmount } from '@/lib/finance/networth.ts';

/**
 * Available and locked money for the screens that add the account balances themselves: the server
 * says how much of each account is locked, and the screen's own total is split, so both parts
 * always add up to it. `split` is null while the amounts are hidden or nothing is locked.
 */
export function useNetWorthSplit(shown: () => boolean, excluded: () => Record<string, boolean>) {
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

    const accountsStore = useAccountsStore();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();

    const lockedAccounts = ref<NetWorthLocked[]>([]);
    let request = 0;

    // Loaded again whenever the accounts are, so a movement or a refresh updates the split.
    watch(() => accountsStore.allAccounts, () => {
        const current = ++request;

        services.getNetWorth(1).then(response => {
            if (current === request) {
                lockedAccounts.value = response.data?.result?.lockedAccounts ?? [];
            }
        }).catch(() => {
            // only a detail under the total: without it the total stands alone
        });
    }, { immediate: true });

    function balanceOf(accountId: string): number | null {
        const account = accountsStore.allAccountsMap[accountId];
        const parent = account ? accountsStore.allAccountsMap[account.parentId] : undefined;

        if (!account || account.hidden || parent?.hidden || excluded()[accountId]) {
            return null;
        }

        return Number(account.balance);
    }

    function convert(amount: number, currency: string): number | null {
        if (currency === userStore.currentUserDefaultCurrency) {
            return amount;
        }

        const exchanged = exchangeRatesStore.getExchangedAmount(parseBigDecimal(amount), currency, userStore.currentUserDefaultCurrency);
        return exchanged ? Number(exchanged.truncate().toString()) : null;
    }

    const split = computed<{ available: string, locked: string } | null>(() => {
        if (!shown()) {
            return null;
        }

        const locked = sumLockedAmount(lockedAccounts.value, balanceOf, convert);

        if (locked <= 0) {
            return null;
        }

        const total = accountsStore.getNetAssets(true, excluded());
        const currency = userStore.currentUserDefaultCurrency;
        const incomplete = (total as BigDecimalWithSuffix).suffix;
        const value = incomplete === undefined ? total : (total as BigDecimalWithSuffix).value;
        const available = (value as ReturnType<typeof parseBigDecimal>).subtract(locked);

        return {
            available: formatAmountToLocalizedNumeralsWithCurrency(incomplete === undefined ? available : { value: available, suffix: incomplete }, currency),
            locked: formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(locked), currency)
        };
    });

    return { split };
}
