// Savings goals (pkg/finance/goals). Amounts are integers in centavos.

import type { SavingsAssetClass, SavingsRedeemRule, SavingsTaxKind, SavingsYieldKind } from './finance_savings.ts';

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
    // 'jar': saved is the value of the goal's own savings box; 'noted': what was written down.
    readonly source: 'jar' | 'noted';
    readonly noted: number;
    // Only set when the place is a savings box.
    readonly netValue: number;
    readonly missingAfterTax: number;
    // What the places of the goal lack to cover what every goal noted there.
    readonly shortfall: number;
}

export type GoalPlaceKind = 'pending' | 'account' | 'jar';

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
    readonly wholeJar: boolean;
    // The fields below come with list.json and get.json only.
    readonly progress?: GoalProgress;
    readonly placeKind?: GoalPlaceKind;
    readonly currency?: string;
    readonly sharedWith?: { readonly id: string; readonly name: string }[];
    readonly places?: { readonly accountId: string; readonly amount: number }[];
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
    // Left out keeps what the goal has (false when the place changes).
    readonly wholeJar?: boolean;
    // What stays with the goal that owned the savings box this one joins.
    readonly jarOwnerAmount?: number;
    // Value frozen when a goal with its own box is concluded; left out means the value after taxes.
    readonly achievedAmount?: number;
}

// Body of add_with_jar.json: a goal and the savings box created for it.
export interface GoalWithJarCreateRequest extends Omit<GoalSaveRequest, 'id' | 'accountId' | 'wholeJar'> {
    readonly jar: {
        readonly name?: string;
        readonly currency?: string;
        readonly yieldKind?: SavingsYieldKind;
        readonly yieldRateBp?: number;
        readonly taxKind?: SavingsTaxKind;
        readonly assetClass?: SavingsAssetClass;
        readonly liquidityDays?: number;
        readonly redeemRule?: SavingsRedeemRule;
        readonly graceDays?: number;
        readonly maturityDate?: string;
        // Money already at the bank and not in the app.
        readonly initialBalance?: number;
        readonly initialUnixTime?: number;
        // Money moved from another account of the app.
        readonly fromAccountId?: string;
        readonly transferAmount?: number;
        readonly categoryId?: string;
    };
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
    // Moves the money from this account to accountId with a new transfer.
    readonly fromAccountId?: string;
    readonly categoryId?: string;
    // Makes a pending goal own the box of its first deposit.
    readonly wholeJar?: boolean;
    readonly jarOwnerAmount?: number;
}
