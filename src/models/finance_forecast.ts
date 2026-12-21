// Response of GET /api/v1/finance/forecast/safe-to-spend.json. Every amount is in centavos.
export interface SafeToSpendResponse {
    readonly currency: string;
    readonly available: number;
    readonly unpaidBills: number;
    readonly unpaidStatements: number;
    readonly unpaidInstallments: number;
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
    readonly skippedCurrencies: string[];
}
