import { computed, ref, watch, type ComputedRef } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { FrequentEntryResponse } from '@/models/finance_suggest.ts';
import type { Transaction } from '@/models/transaction.ts';
import type { TransactionTemplate } from '@/models/transaction_template.ts';

export interface FrequentEntry extends FrequentEntryResponse {
    readonly label: string;
}

// What the user enters again and again, to fill a new entry with one tap. Offered only while
// the description is empty; the amount of the last time is used only if none was typed.
export function useFrequentEntries(transaction: () => Transaction | TransactionTemplate, active: () => boolean): {
    frequentEntries: ComputedRef<FrequentEntry[]>,
    applyFrequentEntry: (entry: FrequentEntry) => void
} {
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
    const accountsStore = useAccountsStore();
    const loaded = ref<{ type: number, items: FrequentEntryResponse[] }>({ type: 0, items: [] });
    let latest = 0;

    watch(() => [active(), transaction().type] as const, ([isActive, type]) => {
        const request = ++latest;

        if (!isActive || (type !== TransactionType.Expense && type !== TransactionType.Income)) {
            return;
        }

        services.getFrequentEntries(type).then(response => {
            if (request === latest) {
                loaded.value = { type, items: response.data?.result ?? [] };
            }
        }).catch(() => {
            // no shortcuts
        });
    }, { immediate: true });

    const frequentEntries = computed<FrequentEntry[]>(() => {
        const current = transaction();

        if (!active() || current.comment || loaded.value.type !== current.type) {
            return [];
        }

        return loaded.value.items.map(item => {
            const currency = accountsStore.allAccountsMap[item.accountId]?.currency;
            return { ...item, label: `${item.comment} · ${formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(item.amount), currency)}` };
        });
    });

    function applyFrequentEntry(entry: FrequentEntry): void {
        const current = transaction();

        if (current.type === TransactionType.Income) {
            current.incomeCategoryId = entry.categoryId;
        } else {
            current.expenseCategoryId = entry.categoryId;
        }

        current.sourceAccountId = entry.accountId;

        if (!current.sourceAmount) {
            current.sourceAmount = entry.amount;
        }

        current.comment = entry.comment;
    }

    return { frequentEntries, applyFrequentEntry };
}
