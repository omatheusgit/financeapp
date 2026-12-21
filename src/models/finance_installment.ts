// Installment plans (pkg/finance/installments). Amounts are integers in centavos.

export interface InstallmentProgress {
    readonly paid: number;
    readonly count: number;
    readonly paidAmount: number;
    readonly remaining: number;
    readonly percent: number;
    readonly nextNumber?: number;
    readonly nextAmount?: number;
    readonly nextDueUnixTime?: number;
    readonly createdNumbers: number[];
}

export interface InstallmentPlanResponse {
    readonly id: string;
    readonly description: string;
    readonly totalAmount: number;
    readonly count: number;
    readonly alreadyPaid: number;
    readonly accountId: string;
    readonly categoryId: string;
    readonly goalId: string;
    readonly goalName: string;
    readonly nextDueYear: number;
    readonly nextDueMonth: number;
    readonly dueDay: number;
    readonly timezoneUtcOffset: number;
    readonly progress?: InstallmentProgress;
}

export interface InstallmentPlanCreateRequest {
    readonly description: string;
    readonly totalAmount: number;
    readonly count: number;
    readonly alreadyPaid: number;
    readonly accountId: string;
    readonly categoryId: string;
    // '0' or omitted when the purchase is not for a goal.
    readonly goalId?: string;
    readonly goalName: string;
    readonly nextDueYear: number;
    readonly nextDueMonth: number;
    readonly dueDay: number;
    readonly timezoneUtcOffset: number;
}

export interface InstallmentGenerateResponse {
    readonly created: number;
    readonly skipped: number;
    readonly failed: number;
}

// Pending installments per month (issue #95), in centavos of the default currency.
export interface InstallmentOutlookItem {
    readonly planId: string;
    readonly description: string;
    readonly number: number;
    readonly count: number;
    readonly amount: number;
}

export interface InstallmentOutlookMonth {
    readonly year: number;
    readonly month: number;
    readonly total: number;
    readonly items: InstallmentOutlookItem[];
}

export interface InstallmentOutlookEnding {
    readonly planId: string;
    readonly description: string;
    readonly lastYear: number;
    readonly lastMonth: number;
}

export interface InstallmentOutlookResponse {
    readonly months: InstallmentOutlookMonth[];
    readonly peak?: InstallmentOutlookMonth;
    readonly totalPending: number;
    readonly endings: InstallmentOutlookEnding[];
}
