// Trips with their own budget (pkg/finance/trips). Amounts are integers in centavos.

export interface TripResponse {
    readonly id: string;
    readonly name: string;
    readonly startDate: string; // YYYY-MM-DD
    readonly endDate: string; // YYYY-MM-DD
    readonly budget: number;
    readonly tagId: string;
}

export interface TripSummaryResponse extends TripResponse {
    readonly spent: number; // default currency only
    readonly count: number;
    readonly otherCurrencyExcluded: boolean;
}

export interface TripExpenseResponse {
    readonly id: string;
    readonly time: number; // unix seconds
    readonly categoryId: string;
    readonly amount: number;
    readonly currency: string;
    readonly comment: string;
}

export interface TripDetailResponse extends TripSummaryResponse {
    readonly expenses: TripExpenseResponse[];
}

export interface TripSaveRequest {
    readonly id?: string;
    readonly name: string;
    readonly startDate: string;
    readonly endDate: string;
    readonly budget: number;
}
