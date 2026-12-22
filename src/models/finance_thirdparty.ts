// Response of GET /api/v1/finance/thirdparty/pending.json. Amounts are in centavos, times in unix seconds.
export interface ThirdPartyEntry {
    readonly time: number;
    readonly amount: number;
    readonly categoryId: string;
    readonly accountId: string;
    readonly comment: string;
}

export interface ThirdPartyPendingResponse {
    readonly currency: string;
    readonly total: number;
    readonly tagFound: boolean;
    readonly tagName: string;
    readonly entries: ThirdPartyEntry[]; // newest first
}
