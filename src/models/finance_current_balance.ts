export interface CurrentBalanceResponse {
    readonly accountId: string;
    readonly balance: number;
}

export interface CurrentBalanceSetRequest {
    readonly accountId: string;
    readonly balance: number;
}
