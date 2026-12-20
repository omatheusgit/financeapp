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
