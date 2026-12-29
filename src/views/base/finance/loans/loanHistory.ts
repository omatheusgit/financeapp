import { computed, ref } from 'vue';

import type { LoanUi } from './ui.ts';

import type { Loan } from '@/models/finance_loans.ts';

export function useLoanHistory(ui: LoanUi) {
    const { tt, formatDate, getAccountName } = ui;

    const opened = ref<boolean>(false);
    const loan = ref<Loan | null>(null);

    const rows = computed<{ title: string, subtitle: string, amount: number }[]>(() => {
        const value = loan.value;

        if (!value) {
            return [];
        }

        return [
            { title: tt('loan.start'), subtitle: formatDate(value.createdUnixTime), amount: value.principalAmount + value.interestAmount },
            ...value.events.map(event => ({
                title: tt(event.kind === 'payment' ? 'loan.payment' : 'loan.interestAdded'),
                subtitle: [formatDate(event.time), event.kind === 'payment' ? getAccountName(event.accountId) : ''].filter(Boolean).join(' · '),
                amount: event.amount
            }))
        ];
    });

    function open(target: Loan): void {
        loan.value = target;
        opened.value = true;
    }

    return { opened, loan, rows, open };
}
