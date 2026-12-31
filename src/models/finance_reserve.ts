// Response of GET /api/v1/finance/reserve.json. Money is in centavos of the default currency.
export interface ReserveResponse {
    readonly total: number; // what the reserve boxes would pay today
    readonly monthlyCost: number; // the owner's when confirmed, else the average
    readonly months: number; // one decimal, rounded down
    readonly confirmed: boolean; // confirmed by the owner, or the last 3 closed months all had expenses
    readonly estimated: boolean; // part of the total is estimated
    readonly suggestedCost: number; // average of the last months
    readonly ownerCost: boolean;
    readonly greenMonths: number; // start investing part
    readonly fullMonths: number; // complete reserve
}

// Body of POST /api/v1/finance/reserve/settings.json. A cost of 0 goes back to the average.
export interface ReserveSettingsRequest {
    readonly monthlyCost: number;
    readonly greenMonths: number;
    readonly fullMonths: number;
}
