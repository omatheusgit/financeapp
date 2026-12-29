// A message to copy; the app sends nothing.
import { ref } from 'vue';

import type { LoanUi } from './ui.ts';

import { getNextInstallment } from '@/lib/finance/loans.ts';
import type { Loan } from '@/models/finance_loans.ts';

export function useLoanCharge(ui: LoanUi) {
    const { tt, formatCents, formatDueDate } = ui;

    const opened = ref<boolean>(false);
    const message = ref<string>('');

    function open(loan: Loan): void {
        const next = getNextInstallment(loan);
        const amount = formatCents(next ? next.amount - next.paidAmount : loan.remainingAmount);
        const hello = loan.person ? tt('format.misc.loanHelloName', { name: loan.person }) : tt('loan.hello');
        const what = loan.count > 1 && next
            ? tt('format.misc.loanChargeInstallment', { number: next.number, count: loan.count, amount })
            : tt('format.misc.loanChargeAll', { amount });
        const date = next?.dueDate ? tt('format.misc.loanChargeDate', { date: formatDueDate(next.dueDate) }) : '';

        message.value = `${hello} ${what}${date}.`;
        opened.value = true;
    }

    return { opened, message, open };
}
