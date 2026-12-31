// Response of GET /api/v1/finance/reserve.json. Money is in centavos of the default currency.
export interface ReserveResponse {
    readonly total: number; // what the reserve boxes would pay today
    readonly monthlyCost: number;
    readonly months: number; // one decimal, rounded down
    readonly confirmed: boolean; // the last 3 closed months all had expenses
    readonly estimated: boolean; // part of the total is estimated
}
