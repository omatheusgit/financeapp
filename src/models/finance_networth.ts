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

// Money of one account that cannot be withdrawn within a day, or that oscillates.
export interface NetWorthLocked {
    readonly accountId: string;
    readonly currency: string;
    readonly amount: number;
}

export interface NetWorthResponse {
    readonly currency: string;
    readonly netWorth: number;
    readonly assets: number;
    readonly liabilities: number;
    // available + locked = netWorth. Missing in an answer cached before they existed.
    readonly available?: number;
    readonly locked?: number;
    readonly lockedAccounts?: NetWorthLocked[];
    readonly groups: NetWorthGroup[];
    readonly history: NetWorthPoint[]; // oldest first, the last one is today
    readonly skippedCurrencies: string[];
}
