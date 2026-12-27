import { ref, computed } from 'vue';

import { useAccountsStore } from '@/stores/account.ts';
import { useUserStore } from '@/stores/user.ts';

import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { sumEstimatedYield } from '@/lib/finance/savings.ts';

/**
 * The estimated, not yet recorded, yield of the savings boxes on visible accounts, for screens
 * that only add recorded balances. It is only a note: when it cannot be loaded it stays zero.
 */
export function useEstimatedSavingsYield(currency: () => string | undefined) {
    const accountsStore = useAccountsStore();
    const userStore = useUserStore();

    const boxes = ref<SavingsBoxResponse[]>([]);

    const estimatedYield = computed<number>(() => sumEstimatedYield(boxes.value, currency() || userStore.currentUserDefaultCurrency,
        new Set(accountsStore.allVisiblePlainAccounts.map(account => account.id))));

    function loadEstimatedYield(): void {
        Promise.all([accountsStore.loadAllAccounts({ force: false }), services.getAllSavingsBoxes()]).then(([, response]) => {
            boxes.value = response.data?.result ?? [];
        }).catch(() => {
            boxes.value = [];
        });
    }

    return { estimatedYield, loadEstimatedYield };
}
