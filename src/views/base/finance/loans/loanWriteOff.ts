// "Calote": the person gives up on what is left.
import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan } from '@/models/finance_loans.ts';

export function useLoanWriteOff(ui: LoanUi, emit: (event: 'changed') => void) {
    const { tt, formatCents } = ui;

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const loan = ref<Loan | null>(null);
    const accountId = ref<string | null>(null);
    let requestKey = '';

    // the lent money left an account the app follows
    const backed = computed<boolean>(() => !!loan.value && loan.value.kind === 'loan'
        && (loan.value.sourceTransactionId !== '0' || loan.value.sourcePlanId !== '0'));
    const lost = computed<number>(() => backed.value && loan.value ? Math.max(loan.value.principalAmount - loan.value.receivedAmount, 0) : 0);
    const accounts = computed(() => ui.getAccounts(true));
    // the loss is booked where the money left from, unless that was a card or the account is gone
    const needsAccount = computed<boolean>(() => lost.value > 0 && !accounts.value.some(account => account.id === loan.value?.sourceAccountId));
    const texts = computed<string[]>(() => {
        const value = loan.value;

        if (!value) {
            return [];
        }

        let effect = tt(backed.value ? 'loan.writeOffInterestOnly' : 'loan.writeOffReminder');

        if (value.kind === 'sale') {
            effect = tt('loan.writeOffSale');
        } else if (lost.value > 0) {
            effect = tt('format.misc.loanWriteOffLoan', { amount: formatCents(lost.value) });
        }

        return [tt('format.misc.loanGiveUp', { amount: formatCents(value.remainingAmount) }), effect];
    });
    const canSubmit = computed<boolean>(() => !submitting.value && (!needsAccount.value || !!accountId.value));

    function open(target: Loan): void {
        loan.value = target;
        accountId.value = null;
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    function submit(): void {
        if (!loan.value || submitting.value) {
            return;
        }

        submitting.value = true;
        services.writeOffLoan({ id: loan.value.id, accountId: needsAccount.value ? accountId.value ?? undefined : undefined }, requestKey).then(() => {
            opened.value = false;
            ui.invalidateLedger();
            emit('changed');
        }).catch(error => {
            ui.handleError(error, 'Unable to save the loan');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, loan, accountId, accounts, needsAccount, texts, canSubmit, open, submit };
}
