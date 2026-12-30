// "É fiado" on the forms that record a new expense: the entry is saved as usual and the loan linked
// to it is created right after (ADR-0039). Shared by the computer and the phone.
import { computed, ref } from 'vue';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useOverviewStore } from '@/stores/overview.ts';
import { useStatisticsStore } from '@/stores/statistics.ts';

import { useOfflineState } from '@/lib/offline.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';

export interface FiadoSource {
    readonly sourceTransactionId?: string;
    readonly sourcePlanId?: string;
}

export interface FiadoEntry {
    // a new expense of the form being filled in
    readonly eligible: boolean;
    readonly accountId: string;
}

// notify shows the message of a record that was not created: a locale key
export function useFiadoMark(entry: () => FiadoEntry, notify: (message: string) => void) {
    const accountsStore = useAccountsStore();
    const userStore = useUserStore();
    const transactionsStore = useTransactionsStore();
    const overviewStore = useOverviewStore();
    const statisticsStore = useStatisticsStore();
    const offline = useOfflineState();

    const marked = ref<boolean>(false);
    const person = ref<string>('');

    // loans only take the default currency
    const applies = computed<boolean>(() => {
        const { eligible, accountId } = entry();
        const currency = accountsStore.allAccountsMap[accountId]?.currency;

        return eligible && (!currency || currency === userStore.currentUserDefaultCurrency);
    });
    // the loan is not kept on the device like the entry is: no switch without connection
    const available = computed<boolean>(() => applies.value && offline.online);

    function reset(): void {
        marked.value = false;
        person.value = '';
    }

    // What was marked, taken before the form is cleared or changed; null when there is nothing to
    // record. Kept when the connection dropped after it was marked, so the person is told.
    function take(): { person: string } | null {
        const taken = marked.value && applies.value ? { person: person.value.trim() } : null;
        reset();
        return taken;
    }

    // Never rejects. The forms wait for it before closing: the screen behind reloads at once, and would
    // count the expense as the person's own if the server had not tagged it yet.
    function record(taken: { person: string }, source: FiadoSource, amount: number, description: string): Promise<void> {
        return services.addLoan({
            ...source,
            kind: 'loan',
            principalAmount: amount,
            person: taken.person,
            description: description.slice(0, 200),
            interestMode: 'none',
            interestRateBp: 0,
            totalAmount: 0,
            count: 1,
            dueDay: 0,
            firstDueYear: 0,
            firstDueMonth: 0
        }, generateRandomUUID()).then(response => {
            if (!response.data?.success) {
                notify('fiadoMark.failed');
                return;
            }

            // the server tags the expense, and may split it
            accountsStore.updateAccountListInvalidState(true);
            transactionsStore.updateTransactionListInvalidState(true);
            overviewStore.updateTransactionOverviewInvalidState(true);
            statisticsStore.updateTransactionStatisticsInvalidState(true);
        }).catch(() => {
            notify('fiadoMark.failed');
        });
    }

    return { marked, person, available, reset, take, record };
}
