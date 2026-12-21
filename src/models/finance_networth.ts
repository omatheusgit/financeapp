// Response of GET /api/v1/finance/networth/summary.json. Every amount is in centavos.
export interface NetWorthGroup {
    readonly category: number; // account category type
    readonly total: number;
    readonly accounts: number;
}

export interface NetWorthPoint {
    readonly year: number;
    readonly month: number;
    readonly netWorth: number;
}

export interface NetWorthResponse {
    readonly currency: string;
    readonly netWorth: number;
    readonly assets: number;
    readonly liabilities: number;
    readonly groups: NetWorthGroup[];
    readonly history: NetWorthPoint[]; // oldest first, the last one is today
    readonly skippedCurrencies: string[];
}
