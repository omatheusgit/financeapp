import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import { getAmountUpTo, getPaymentTime, getTodayDate, getUnpaidInstallments } from '@/lib/finance/loans.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan } from '@/models/finance_loans.ts';

export function useLoanReceive(ui: LoanUi, emit: (event: 'changed') => void) {
    const { tt } = ui;

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const loan = ref<Loan | null>(null);
    const mode = ref<'installment' | 'all' | 'other'>('all');
    const upTo = ref<number>(1);
    const otherText = ref<string>('');
    const accountId = ref<string | null>(null);
    const date = ref<string>('');
    let requestKey = '';

    const accounts = computed(() => ui.getAccounts(true));
    const unpaid = computed(() => loan.value ? getUnpaidInstallments(loan.value) : []);
    const modes = computed(() => [
        ...(loan.value && loan.value.count > 1 ? [{ value: 'installment' as const, title: tt('loan.installment') }] : []),
        { value: 'all' as const, title: tt('loan.allLeft') },
        { value: 'other' as const, title: tt('loan.otherValue') }
    ]);
    const amount = computed<number>(() => {
        if (!loan.value) {
            return 0;
        }

        if (mode.value === 'installment') {
            return getAmountUpTo(loan.value, upTo.value);
        }

        return mode.value === 'all' ? loan.value.remainingAmount : parseAmountTextToCents(otherText.value) ?? 0;
    });
    const tooMuch = computed<boolean>(() => amount.value > (loan.value?.remainingAmount ?? 0));
    const afterText = computed<string>(() => {
        const remaining = loan.value?.remainingAmount ?? 0;

        return tooMuch.value
            ? tt('format.misc.loanAboveOwed', { amount: ui.formatCents(remaining) })
            : tt('format.misc.loanWillRemain', { amount: ui.formatCents(remaining - amount.value) });
    });
    const canSubmit = computed<boolean>(() => !submitting.value && !!accountId.value && !!date.value
        && amount.value > 0 && !tooMuch.value);

    function open(target: Loan): void {
        loan.value = target;
        mode.value = target.count > 1 ? 'installment' : 'all';
        upTo.value = getUnpaidInstallments(target)[0]?.number ?? 1;
        otherText.value = '';
        accountId.value = (accounts.value.find(account => account.id === target.sourceAccountId) ?? accounts.value[0])?.id ?? null;
        date.value = getTodayDate();
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    function submit(): void {
        if (!loan.value || !accountId.value || !canSubmit.value) {
            return;
        }

        submitting.value = true;
        services.addLoanPayment({ id: loan.value.id, amount: amount.value, accountId: accountId.value, time: getPaymentTime(date.value) }, requestKey).then(() => {
            opened.value = false;
            ui.invalidateLedger();
            ui.showToast('loan.receivedToast');
            emit('changed');
        }).catch(error => {
            ui.handleError(error, 'Unable to save the loan');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, loan, mode, modes, upTo, otherText, accountId, date, accounts, unpaid, amount, tooMuch, afterText, canSubmit, open, submit };
}
