// The texts of one loan card.
import { computed } from 'vue';

import type { LoanUi } from './ui.ts';

import { getNextInstallment, isLoanClosed } from '@/lib/finance/loans.ts';
import type { Loan } from '@/models/finance_loans.ts';

export function useLoanCard(ui: LoanUi, props: { readonly loan: Loan }) {
    const { tt, formatCents, formatDueDate } = ui;

    const closed = computed<boolean>(() => isLoanClosed(props.loan));
    const next = computed(() => getNextInstallment(props.loan));
    const name = computed<string>(() => props.loan.person || tt('loan.noName'));
    const kind = computed<string>(() => {
        const text = tt(props.loan.kind === 'loan' ? 'loan.kindLoan' : 'loan.kindSale');

        return props.loan.description ? `${text} · ${props.loan.description}` : text;
    });
    const chip = computed<{ text: string, tone: 'error' | 'warning' | 'primary' }>(() => {
        switch (props.loan.state) {
            case 'late': return { text: tt('loan.state.late'), tone: 'error' };
            case 'due_today': return { text: tt('loan.state.dueToday'), tone: 'warning' };
            case 'received': return { text: tt('loan.state.received'), tone: 'primary' };
            case 'written_off': return { text: tt('loan.writeOff'), tone: 'error' };
            default: return { text: tt('loan.state.open'), tone: 'primary' };
        }
    });
    const terms = computed<string>(() => tt('format.misc.loanTerms', {
        principal: formatCents(props.loan.principalAmount),
        interest: formatCents(props.loan.interestAmount + props.loan.extraInterestAmount),
        count: props.loan.count > 1 ? `${props.loan.count}x` : tt('loan.atOnce')
    }));
    const progress = computed<number>(() => props.loan.totalAmount ? props.loan.receivedAmount * 100 / props.loan.totalAmount : 0);
    const showNext = computed<boolean>(() => !!next.value && !closed.value && (props.loan.count > 1 || !!next.value.dueDate));
    const nextText = computed<string>(() => {
        const item = next.value;

        if (!item) {
            return '';
        }

        const amount = formatCents(item.amount - item.paidAmount);
        const label = props.loan.count > 1
            ? tt('format.misc.loanInstallment', { number: item.number, count: props.loan.count, amount })
            : tt('format.misc.loanSingle', { amount });

        return item.dueDate ? tt('format.misc.loanOn', { label, date: formatDueDate(item.dueDate) }) : label;
    });

    return { closed, name, kind, chip, terms, progress, showNext, nextText };
}
