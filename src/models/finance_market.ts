// Official rates and the net yield calculator (pkg/finance/investments, issue #629).
export type OfficialRateKey = 'selic' | 'cdi' | 'ipca12m' | 'savings';

export interface OfficialRateResponse {
    readonly key: OfficialRateKey;
    // percent * 10^8
    readonly valueE8: number;
    // YYYY-MM-DD
    readonly date: string;
}

export interface MarketResponse {
    readonly rates: OfficialRateResponse[];
}

export interface CompareRequest {
    // centavos
    readonly amount: number;
    readonly days: number;
    // percent of the CDI in basis points
    readonly cdbBp: number;
    readonly lciBp: number;
}

export interface OfferResponse {
    readonly gross: number;
    readonly iof: number;
    readonly ir: number;
    readonly irRateBp: number;
    readonly iofPercent: number;
    // gross minus both taxes
    readonly yield: number;
    readonly total: number;
}

export interface ComparisonResponse {
    readonly cdiYearE8: number;
    readonly cdiDate: string;
    readonly issueDate: string;
    readonly cdb: OfferResponse;
    readonly lci: OfferResponse;
}
