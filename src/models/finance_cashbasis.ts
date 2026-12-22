// Response of GET /api/v1/finance/cashbasis/compare.json. Amounts are in centavos.
export interface CashBasisMonth {
    readonly year: number;
    readonly month: number;
    readonly accrual: number; // spending by purchase month
    readonly cash: number; // card purchases by the month their statement is due
}

export interface CashBasisResponse {
    readonly currency: string;
    readonly months: CashBasisMonth[]; // oldest first, the last one is next month
    readonly unconfiguredCards: number;
}
