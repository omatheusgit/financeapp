import { ref, computed } from 'vue';

import type { LoanUi } from './ui.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import { isLoanClosed, sortLoans } from '@/lib/finance/loans.ts';
import services from '@/lib/services.ts';
import { TransactionTag } from '@/models/transaction_tag.ts';
import type { Loan, LoanSummaryResponse } from '@/models/finance_loans.ts';

export function useLoanList(ui: LoanUi) {
    const accountsStore = useAccountsStore();
    const tagsStore = useTransactionTagsStore();

    const loading = ref<boolean>(true);
    const data = ref<LoanSummaryResponse | null>(null);
    const tab = ref<'open' | 'closed'>('open');
    // the name of the tag, only while it does not exist
    const tagName = ref<string>('');
    const creatingTag = ref<boolean>(false);

    const shown = computed<Loan[]>(() => sortLoans((data.value?.loans ?? []).filter(loan => isLoanClosed(loan) === (tab.value === 'closed'))));

    function reload(done?: () => void): void {
        loading.value = true;

        Promise.all([services.getLoanSummary(), services.getThirdPartyPending(), accountsStore.loadAllAccounts({ force: false })]).then(([response, pending]) => {
            data.value = response.data?.result ?? null;
            tagName.value = pending.data?.result && !pending.data.result.tagFound ? pending.data.result.tagName : '';
        }).catch(error => {
            ui.handleError(error, 'Unable to retrieve the loans');
        }).finally(() => {
            loading.value = false;
            done?.();
        });
    }

    function createTag(): void {
        creatingTag.value = true;

        tagsStore.saveTag({ tag: TransactionTag.createNewTag(tagName.value) }).then(() => {
            reload();
        }).catch(error => {
            ui.handleError(error, 'Unable to add tag');
        }).finally(() => {
            creatingTag.value = false;
        });
    }

    return { loading, data, tab, tagName, creatingTag, shown, reload, createTag };
}
