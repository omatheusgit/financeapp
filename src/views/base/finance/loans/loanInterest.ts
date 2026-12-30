// "Mais juros": an amount added on top of what is owed.
import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import { centsToText } from '@/lib/finance/save.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan } from '@/models/finance_loans.ts';

export const LOAN_INTEREST_SHORTCUTS = [5, 10];

export function useLoanInterest(ui: LoanUi, emit: (event: 'changed') => void) {
    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const loan = ref<Loan | null>(null);
    const amountText = ref<string>('');
    let requestKey = '';

    const amount = computed<number>(() => parseAmountTextToCents(amountText.value) ?? 0);

    function open(target: Loan): void {
        loan.value = target;
        amountText.value = '';
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    function addPercent(percent: number): void {
        amountText.value = centsToText(Math.round((loan.value?.remainingAmount ?? 0) * percent / 100));
    }

    function submit(): void {
        if (!loan.value || amount.value <= 0 || submitting.value) {
            return;
        }

        submitting.value = true;
        services.addLoanInterest({ id: loan.value.id, amount: amount.value }, requestKey).then(() => {
            opened.value = false;
            emit('changed');
        }).catch(error => {
            ui.handleError(error, 'Unable to save the loan');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, loan, amountText, amount, open, addPercent, submit };
}
