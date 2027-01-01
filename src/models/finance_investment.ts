// Investments noted by hand (pkg/finance/investments). Amounts are integers in centavos.

export type InvestmentType = 'cdb' | 'treasury' | 'lci_lca' | 'fund' | 'fii' | 'etf' | 'other';
export type InvestmentIndexer = 'none' | 'cdi_percent' | 'ipca_plus' | 'fixed' | 'selic';
export type InvestmentLiquidity = 'daily' | 'at_maturity' | 'unknown';

export interface InvestmentResponse {
    readonly accountId: string;
    readonly type: InvestmentType;
    readonly institution: string;
    readonly indexer: InvestmentIndexer;
    // 10000 = 100% of the CDI; 100 = 1% a year for the other indexers
    readonly rateBp: number;
    // "YYYY-MM-DD", "" when there is none
    readonly maturityDate: string;
    readonly liquidity: InvestmentLiquidity;
    // quotas of a FII or ETF in millionths, 0 when not informed
    readonly quantityMicro: number;
    // centavos per quota, 0 when unknown
    readonly averagePrice: number;
    // false when only the value of that day was noted: invested and result count from that day
    readonly investedKnown: boolean;
    readonly createdUnixTime: number;
    readonly name: string;
    readonly currency: string;
    readonly invested: number;
    readonly value: number;
    readonly result: number;
    // when the owner last gave the value
    readonly valueUnixTime: number;
}

export interface InvestmentDetailsRequest {
    readonly type: InvestmentType;
    readonly institution: string;
    readonly indexer: InvestmentIndexer;
    readonly rateBp: number;
    readonly maturityDate: string;
    readonly liquidity: InvestmentLiquidity;
    readonly quantityMicro: number;
}

// Either amount (with unixTime, fromAccountId "0" = outside the app, and an optional currentValue)
// or only currentValue.
export interface InvestmentCreateRequest extends InvestmentDetailsRequest {
    readonly name: string;
    readonly currency: string;
    readonly amount: number;
    readonly unixTime: number;
    readonly fromAccountId: string;
    readonly currentValue: number;
}

export interface InvestmentModifyRequest extends InvestmentDetailsRequest {
    readonly accountId: string;
    readonly name: string;
}

export interface InvestmentDeleteRequest {
    readonly accountId: string;
    // without it the money stays on the account
    readonly toAccountId?: string;
    readonly balance?: number;
}

export interface InvestmentDepositRequest {
    readonly accountId: string;
    readonly fromAccountId: string;
    readonly amount: number;
    readonly unixTime: number;
    // quotas bought, in millionths (FII and ETF only)
    readonly quantityMicro?: number;
}

export interface InvestmentRedeemRequest {
    readonly accountId: string;
    readonly toAccountId: string;
    readonly amount: number;
    readonly unixTime: number;
    // quotas sold, in millionths (FII and ETF only)
    readonly quantityMicro?: number;
}

export interface InvestmentValueRequest {
    readonly accountId: string;
    readonly value: number;
}

export interface InvestmentValueResponse {
    // yield (positive) or loss
    readonly difference: number;
    readonly holding: InvestmentResponse;
}

// A holding with money that matures within 30 days and was not dismissed yet.
export interface InvestmentNotice {
    readonly accountId: string;
    readonly name: string;
    readonly currency: string;
    readonly value: number;
    // "YYYY-MM-DD"
    readonly maturityDate: string;
    // days left, 0 on the day
    readonly days: number;
    // 30 or 7: each step is dismissed on its own
    readonly step: number;
}

export interface InvestmentDismissNoticeRequest {
    readonly accountId: string;
    readonly maturityDate: string;
    readonly step: number;
}

// A month of evolution.json: the position at its end, today for the current one. null = not computable.
export interface EvolutionPoint {
    readonly year: number;
    readonly month: number;
    // "YYYY-MM-DD"
    readonly date: string;
    readonly value: number | null;
    readonly invested: number;
    // the same money at 100% of the CDI, before tax, and only corrected by the IPCA
    readonly cdiValue: number | null;
    readonly ipcaValue: number | null;
    readonly ipcaPartial: boolean;
    readonly missing: string[];
}

export interface EvolutionAccount {
    readonly accountId: string;
    readonly name: string;
    readonly kind: 'holding' | 'box';
    // "YYYY-MM-DD" of its first money, "" when it never had any
    readonly since: string;
    readonly investedKnown: boolean;
}

export interface EvolutionResponse {
    readonly currency: string;
    readonly points: EvolutionPoint[];
    readonly accounts: EvolutionAccount[];
    readonly cdiThrough: string;
    // "YYYY-MM"
    readonly ipcaThrough: string;
    readonly skippedCurrencies: string[];
}

export type InvestmentDividendStatus = 'received' | 'expected';

// What a holding paid, or what is expected from it (ADR-0048).
export interface InvestmentDividend {
    readonly id: string;
    // the holding
    readonly accountId: string;
    readonly holdingName: string;
    readonly holdingDeleted: boolean;
    readonly currency: string;
    readonly amount: number;
    // "YYYY-MM-DD"
    readonly date: string;
    // account that got the money, "0" for outside the app
    readonly toAccountId: string;
    readonly status: InvestmentDividendStatus;
    // the income entry, "0" when no money moved in the app
    readonly transactionId: string;
}

export interface InvestmentDividendMonth {
    readonly year: number;
    readonly month: number;
    readonly total: number;
}

export interface InvestmentDividendsResponse {
    readonly currency: string;
    readonly dividends: InvestmentDividend[];
    // the last 12, oldest first
    readonly months: InvestmentDividendMonth[];
    readonly yearTotal: number;
    readonly yearAverage: number;
    readonly expectedTotal: number;
    readonly skippedCurrencies: string[];
}

export interface InvestmentDividendModifyRequest {
    readonly id: string;
    readonly amount: number;
    readonly date: string;
    readonly toAccountId: string;
}

export interface InvestmentDividendCreateRequest {
    readonly accountId: string;
    readonly amount: number;
    readonly date: string;
    readonly toAccountId: string;
    readonly status: InvestmentDividendStatus;
}
