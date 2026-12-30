// Contract of /api/v1/finance/loans ("Fiado", ADR-0037). Amounts are in centavos, times in unix seconds.
export type LoanKind = 'loan' | 'sale';
export type LoanInterestMode = 'none' | 'monthly' | 'yearly' | 'total';
export type LoanState = 'received' | 'written_off' | 'late' | 'due_today' | 'open';
export type LoanInstallmentState = 'paid' | 'late' | 'due_today' | 'partial' | 'upcoming' | 'written_off';

export interface LoanInstallment {
    readonly number: number;
    readonly amount: number;
    readonly paidAmount: number;
    readonly dueDate: string; // YYYY-MM-DD, empty without a due day
    readonly state: LoanInstallmentState;
}

export interface LoanEvent {
    readonly id: string;
    readonly kind: 'payment' | 'interest';
    readonly amount: number;
    readonly accountId: string;
    readonly time: number;
}

export interface Loan {
    readonly id: string;
    readonly person: string;
    readonly description: string;
    readonly kind: LoanKind;
    readonly principalAmount: number;
    readonly interestAmount: number; // set on the loan, without what was added later
    readonly interestMode: LoanInterestMode;
    readonly interestRateBp: number;
    readonly count: number;
    readonly dueDay: number; // 0 means no due date
    readonly firstDueYear: number;
    readonly firstDueMonth: number;
    readonly sourceTransactionId: string; // "0" when not linked
    readonly sourcePlanId: string;
    readonly sourceAccountId: string;
    readonly status: 'open' | 'written_off';
    readonly writtenOffAmount: number;
    readonly writtenOffUnixTime: number;
    readonly createdUnixTime: number;
    readonly totalAmount: number;
    readonly extraInterestAmount: number;
    readonly receivedAmount: number;
    readonly remainingAmount: number;
    readonly state: LoanState;
    readonly incomplete: boolean;
    readonly installments: LoanInstallment[];
    readonly events: LoanEvent[];
}

export interface UnlinkedExpense {
    readonly transactionId: string;
    readonly planId: string; // "0" unless it is an installment of a purchase
    readonly time: number;
    readonly amount: number;
    readonly comment: string;
}

// An installment due today or late.
export interface LoanReminder {
    readonly loanId: string;
    readonly person: string;
    readonly description: string;
    readonly number: number;
    readonly count: number;
    readonly dueDate: string; // YYYY-MM-DD
    readonly amount: number; // still missing on that installment
    readonly state: 'late' | 'due_today';
}

export interface LoanSummaryResponse {
    readonly currency: string;
    readonly totalRemaining: number;
    readonly loans: Loan[];
    readonly reminders: LoanReminder[];
    readonly unlinked: UnlinkedExpense[];
}

export interface LoanTerms {
    readonly person: string;
    readonly description: string;
    readonly interestMode: LoanInterestMode;
    readonly interestRateBp: number;
    readonly totalAmount: number; // only for the "total" mode
    readonly count: number;
    readonly dueDay: number;
    readonly firstDueYear: number;
    readonly firstDueMonth: number;
}

export interface LoanAddRequest extends LoanTerms {
    readonly kind: LoanKind;
    readonly principalAmount: number;
    readonly sourceAccountId?: string;
    readonly sourceTransactionId?: string;
}

export interface LoanModifyRequest extends LoanTerms {
    readonly id: string;
    readonly principalAmount: number; // 0 keeps it
}

export interface LoanPaymentRequest {
    readonly id: string;
    readonly amount: number;
    readonly accountId: string;
    readonly time: number; // 0 means now
}

export interface LoanWriteOffRequest {
    readonly id: string;
    readonly accountId?: string;
}
