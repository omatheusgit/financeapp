// Savings goals (pkg/finance/goals). Amounts are integers in centavos.

export type GoalStatus = 'active' | 'done' | 'archived';

export interface GoalProgress {
    readonly saved: number;
    readonly remaining: number;
    readonly percent: number;
    readonly reached: boolean;
    readonly hasTargetDate: boolean;
    readonly monthsLeft: number;
    readonly monthlyNeeded: number;
    readonly overdue: boolean;
    readonly onTrack: boolean;
}

export interface GoalResponse {
    readonly id: string;
    readonly name: string;
    readonly icon: string;
    readonly color: string;
    readonly targetAmount: number;
    readonly initialAmount: number;
    readonly targetUnixTime: number;
    readonly accountId: string;
    readonly status: GoalStatus;
    readonly displayOrder: number;
    readonly createdUnixTime: number;
    readonly progress?: GoalProgress;
}

export interface GoalSaveRequest {
    readonly id?: string;
    readonly name: string;
    readonly icon: string;
    readonly color: string;
    readonly targetAmount: number;
    readonly initialAmount: number;
    readonly targetUnixTime: number;
    readonly accountId: string;
    readonly status: GoalStatus;
    readonly displayOrder: number;
}

export interface GoalContributionResponse {
    readonly id: string;
    readonly goalId: string;
    readonly transactionId: string;
    readonly accountId: string;
    readonly amount: number;
    readonly createdUnixTime: number;
    readonly transactionTime: number;
    readonly transactionType: number;
    readonly transactionAmount: number;
    readonly comment: string;
    readonly transactionFound: boolean;
}

export interface GoalContributionCreateRequest {
    readonly goalId: string;
    // '0' or omitted for an account-only contribution.
    readonly transactionId?: string;
    // Where the money is. Required when there is no transactionId.
    readonly accountId?: string;
    readonly amount: number;
}
