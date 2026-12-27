// Response of GET /api/v1/finance/forecast/safe-to-spend.json. Every amount is in centavos.
export interface SafeToSpendResponse {
    readonly currency: string;
    readonly available: number;
    readonly cardDebt: number;
    readonly unpaidBills: number;
    readonly unpaidInstallments: number;
    readonly incoming: number; // scheduled income still to arrive this month
    readonly toSave: number; // still to be put aside this month
    readonly savingTarget: number; // wanted every month, 0 when not set
    readonly saved: number; // already put aside this month
    readonly hasScheduledIncome: boolean;
    readonly reservedForGoals: number; // noted for goals in accounts to spend
    readonly safeToSpend: number;
    readonly daysLeft: number;
    readonly perDay: number;
    readonly skippedCurrencies: string[];
}

// One month of GET /api/v1/finance/forecast/projection.json. Every amount is in centavos.
export interface ProjectionMonth {
    readonly year: number;
    readonly month: number;
    readonly income: number;
    readonly bills: number;
    readonly statements: number;
    readonly installments: number;
    readonly variable: number;
    readonly net: number;
    readonly endBalance: number;
}

export interface ProjectionResponse {
    readonly currency: string;
    readonly startBalance: number;
    readonly averageIncome: number;
    readonly averageExpense: number;
    readonly variableEstimate: number;
    readonly hasHistory: boolean;
    readonly months: ProjectionMonth[];
    readonly unscheduledCardDebt: number; // inside the statements of the first month
    readonly skippedCurrencies: string[];
}

// One payment of GET /api/v1/finance/forecast/upcoming.json. Amounts are in centavos.
export interface UpcomingItem {
    readonly kind: 'bill' | 'installment' | 'card';
    readonly name: string;
    readonly amount: number;
    readonly currency: string;
    readonly dueUnixTime: number;
    readonly daysUntil: number;
    readonly categoryId: string;
    readonly accountId: string;
}

export interface UpcomingResponse {
    readonly items: UpcomingItem[];
}
