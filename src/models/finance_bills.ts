// Card statements (pkg/finance/cards) and recurring bills (pkg/finance/bills).
// Amounts are integers in centavos. Year and month are the month the item is due.

export type CardStatementStatus = 'open' | 'closed' | 'paid';

export interface CardStatementResponse {
    readonly year: number;
    readonly month: number;
    readonly periodStartUnixTime: number;
    readonly closingUnixTime: number;
    readonly dueUnixTime: number;
    readonly amount: number;
    readonly status: CardStatementStatus;
    readonly overdue: boolean;
    readonly paidAmount: number;
    readonly paidUnixTime: number;
    readonly paymentTransactionId: string;
    readonly paymentTransferCreated: boolean;
    /** Total informed without the purchases, 0 when none. */
    readonly declaredTotal: number;
}

/** One item of cards/statements.json: a statement with the card it belongs to. */
export interface CardStatementListItemResponse extends CardStatementResponse {
    readonly accountId: string;
    readonly currency: string;
}

export interface CardStatementsRequest {
    readonly accountId?: string;
    readonly fromYear: number;
    readonly fromMonth: number;
    readonly toYear: number;
    readonly toMonth: number;
}

export interface CardResponse {
    readonly accountId: string;
    readonly name: string;
    readonly currency: string;
    readonly configured: boolean;
    readonly closingDay: number;
    readonly dueDay: number;
    readonly statement?: CardStatementResponse;
    /** What the card was created owing, while it still owes something; 0 when none. */
    readonly openingDebt: number;
    readonly openingTransactionId: string;
}

export interface YearMonthRequest {
    readonly year: number;
    readonly month: number;
}

export interface CardSettingsSaveRequest {
    readonly accountId: string;
    readonly closingDay: number;
    readonly dueDay: number;
}

export interface CardSettingsResponse {
    readonly accountId: string;
    readonly closingDay: number;
    readonly dueDay: number;
}

export interface CardSettingsDeleteRequest {
    readonly accountId: string;
}

export interface CardStatementMarkPaidRequest {
    readonly accountId: string;
    readonly year: number;
    readonly month: number;
    readonly paidAmount: number;
    readonly paidUnixTime: number;
    readonly createTransfer?: boolean;
    readonly sourceAccountId?: string;
}

export interface CardStatementUnmarkPaidRequest {
    readonly accountId: string;
    readonly year: number;
    readonly month: number;
}

export interface CardStatementSetTotalRequest {
    readonly accountId: string;
    readonly year: number;
    readonly month: number;
    /** Centavos; 0 removes the informed total. */
    readonly total: number;
}

export interface RecurringBillResponse {
    readonly id: string;
    readonly name: string;
    readonly accountId: string;
    readonly categoryId: string;
    readonly expectedAmount: number;
    readonly dueDay: number;
    readonly startYear: number;
    readonly startMonth: number;
    readonly endYear: number;
    readonly endMonth: number;
    readonly active: boolean;
    readonly displayOrder: number;
}

export interface RecurringBillSaveRequest {
    readonly id?: string;
    readonly name: string;
    readonly expectedAmount: number;
    readonly dueDay: number;
    readonly accountId: string;
    readonly categoryId: string;
    readonly startYear: number;
    readonly startMonth: number;
    readonly endYear: number;
    readonly endMonth: number;
    readonly active: boolean;
}

export interface RecurringBillDeleteRequest {
    readonly id: string;
}

export interface RecurringBillOccurrenceResponse {
    readonly id: string;
    readonly billId: string;
    readonly name: string;
    readonly accountId: string;
    readonly categoryId: string;
    readonly year: number;
    readonly month: number;
    readonly dueUnixTime: number;
    readonly expectedAmount: number;
    readonly paid: boolean;
    readonly paidAmount: number;
    readonly paidUnixTime: number;
    readonly hasExpense: boolean;
    readonly overdue: boolean;
}

export interface RecurringBillMarkPaidRequest {
    readonly id: string;
    readonly paidAmount: number;
    readonly paidUnixTime: number;
    readonly createExpense?: boolean;
    readonly accountId?: string;
    readonly categoryId?: string;
}

export interface RecurringBillUnmarkPaidRequest {
    readonly id: string;
}

// Statement PDF check (pkg/finance/statementcheck). Amounts are centavos, dates are YYYY-MM-DD.
// A positive amount is a charge, a negative one a credit or refund.

export interface StatementCheckLine {
    readonly date: string;
    readonly description: string;
    readonly amount: number;
    readonly kind: 'purchase' | 'payment';
    readonly installmentNo: number;
    readonly installmentTotal: number;
}

export interface StatementCheckEntry {
    readonly id: string;
    readonly date: string;
    readonly description: string;
    readonly amount: number;
}

export interface StatementCheckMatch {
    readonly line: StatementCheckLine;
    readonly entry: StatementCheckEntry;
}

export interface StatementCheckMismatch extends StatementCheckMatch {
    /** Statement amount minus app amount. */
    readonly difference: number;
}

export interface StatementCheckRequest {
    readonly accountId: string;
    readonly year: number;
    readonly month: number;
    readonly file: File;
}

export interface StatementCheckResponse {
    readonly matched: StatementCheckMatch[];
    readonly missingInApp: StatementCheckLine[];
    readonly extraInApp: StatementCheckEntry[];
    readonly amountMismatch: StatementCheckMismatch[];
    readonly statementTotal: number;
    readonly appTotal: number;
    readonly difference: number;
    readonly periodStart: string;
    readonly periodEnd: string;
    readonly linesRead: number;
    readonly paymentsIgnored: number;
}
