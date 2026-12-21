// Response of GET /api/v1/finance/recurring/detect.json. Every amount is in centavos and
// every time is unix seconds.
export interface RecurringExpenseItem {
    readonly name: string;
    readonly categoryId: string;
    readonly accountId: string;
    readonly amount: number;
    readonly fixed: boolean;
    readonly count: number;
    readonly firstTime: number;
    readonly lastTime: number;
    readonly nextTime: number;
    readonly monthlyCost: number;
    readonly annualCost: number;
    readonly priceChanged: boolean;
    readonly previousAmount: number;
    readonly status: 'active' | 'ended';
}

export interface RecurringExpensesResponse {
    readonly currency: string;
    readonly items: RecurringExpenseItem[];
    readonly monthlyTotal: number;
    readonly annualTotal: number;
    readonly priceChangeCount: number;
}
