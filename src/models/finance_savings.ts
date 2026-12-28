// Savings boxes (pkg/finance/savings). Amounts are integers in centavos.

export type SavingsYieldKind = 'none' | 'cdi_percent' | 'fixed_rate';
export type SavingsTaxKind = 'ir_regressive' | 'exempt' | 'lci' | 'lca';
export type SavingsAssetClass = 'reserve' | 'fixed_income' | 'variable_income';
export type SavingsRedeemRule = 'unknown' | 'daily' | 'grace' | 'maturity';
export type SavingsCheckKind = 'none' | 'yield' | 'deposit' | 'withdrawal';

export interface SavingsCheckResponse {
    readonly id: string;
    readonly accountId: string;
    readonly checkedUnixTime: number;
    readonly typedValue: number;
    readonly recordedBalance: number;
    readonly expectedValue: number;
    readonly kind: SavingsCheckKind;
    readonly amount: number;
    readonly transactionId: string;
    readonly createdUnixTime: number;
}

export interface SavingsInflationResponse {
    // Newest IPCA month published, "YYYY-MM-01"; percentages are rates, not money.
    readonly month: string;
    readonly monthYield: number;
    readonly monthIpca: number;
    readonly aboveMonth: boolean;
    readonly has12: boolean;
    readonly yield12: number;
    readonly ipca12: number;
    readonly above12: boolean;
}

// What redeeming today would pay, by estimate. net = available + locked + uncredited.
export interface SavingsWithdrawalResponse {
    // 'savings' is poupança, whose rule is set by law.
    readonly rule: SavingsRedeemRule | 'savings';
    readonly gain: number;
    readonly iof: number;
    readonly ir: number;
    readonly net: number;
    // Always 0 when the rule is unknown.
    readonly available: number;
    readonly locked: number;
    readonly nextUnlockDate: string;
    readonly nextUnlockAmount: number;
    readonly uncredited: number;
}

export interface SavingsBoxResponse {
    readonly accountId: string;
    readonly yieldKind: SavingsYieldKind;
    readonly yieldRateBp: number;
    readonly taxKind: SavingsTaxKind;
    readonly assetClass: SavingsAssetClass;
    readonly liquidityDays: number;
    readonly goalId: string;
    readonly redeemRule: SavingsRedeemRule;
    readonly graceDays: number;
    // "YYYY-MM-DD", "" when the rule is not maturity.
    readonly maturityDate: string;
    readonly createdUnixTime: number;
    // Where the money came from and goes back to, "0" when the box has no such account.
    readonly parentAccountId: string;
    readonly name: string;
    readonly withdrawal: SavingsWithdrawalResponse;
    readonly currency: string;
    readonly icon: string;
    readonly color: string;
    readonly balance: number;
    readonly principal: number;
    readonly pendingYield: number;
    readonly expected: number;
    readonly dailyYield: number;
    readonly monthYield: number;
    readonly monthYieldEstimated: number;
    readonly rateDate: string;
    readonly openLots: number;
    readonly underIof: number;
    readonly iofFreeDate: string;
    readonly lastCheck?: SavingsCheckResponse;
    readonly inflation?: SavingsInflationResponse;
}

export interface SavingsLotResponse {
    readonly transactionId: string;
    readonly unixTime: number;
    readonly amount: number;
    readonly remaining: number;
}

export interface SavingsLotTaxResponse {
    readonly daysHeld: number;
    readonly iofPercent: number;
    readonly iofNorm: string;
    readonly iofFreeDate: string;
    readonly irRateBp: number;
    readonly irNorm: string;
    readonly nextIrRateBp: number;
    readonly nextIrDate: string;
    readonly iof: number;
    readonly ir: number;
}

export interface SavingsLotViewResponse extends SavingsLotResponse {
    readonly gain: number;
    readonly tax: SavingsLotTaxResponse;
    readonly net: number;
    // "" when nothing holds the deposit.
    readonly unlockDate: string;
}

export interface SavingsRedemptionResponse {
    readonly gain: number;
    readonly iof: number;
    readonly ir: number;
    readonly net: number;
}

export interface SavingsBoxDetailResponse extends SavingsBoxResponse {
    readonly lots: SavingsLotViewResponse[];
    readonly redemption: SavingsRedemptionResponse;
    readonly checks: SavingsCheckResponse[];
}

export interface SavingsBoxSaveRequest {
    readonly accountId: string;
    readonly yieldKind: SavingsYieldKind;
    readonly yieldRateBp: number;
    readonly taxKind: SavingsTaxKind;
    /** Optional: left out, an existing box keeps its class and a new one is a reserve. */
    readonly assetClass?: SavingsAssetClass;
    readonly liquidityDays: number;
    readonly goalId: string;
    /** Optional: left out, an existing box keeps its rule. */
    readonly redeemRule?: SavingsRedeemRule;
    readonly graceDays?: number;
    readonly maturityDate?: string;
    /** Centavos the box already held before the app; only used when the box is created. */
    readonly initialBalance?: number;
    /** Unix time of that balance; 0 or omitted means now. */
    readonly initialUnixTime?: number;
    /** With accountId "0" the box gets its own account, and amount leaves fromAccountId. */
    readonly name?: string;
    readonly currency?: string;
    readonly fromAccountId?: string;
    readonly amount?: number;
}

export interface SavingsSuggestionResponse {
    readonly recordedBalance: number;
    readonly expectedValue: number;
    readonly typedValue: number;
    readonly difference: number;
    readonly fromExpected: number;
    readonly kind: SavingsCheckKind;
    readonly allowed: SavingsCheckKind[];
    readonly amount: number;
}

export interface SavingsCheckRequest {
    readonly accountId: string;
    readonly value: number;
}

export interface SavingsConfirmRequest {
    readonly accountId: string;
    readonly value: number;
    readonly recordedBalance: number;
    readonly kind: SavingsCheckKind;
    readonly categoryId: string;
    readonly otherAccountId: string;
    readonly unixTime: number;
}

// One closed month of one box (GET v1/finance/savings/months.json). "month" is "YYYY-MM".
export interface SavingsMonthResponse {
    readonly accountId: string;
    readonly month: string;
    readonly confirmed: number;
    readonly estimated: number;
    readonly zone: string;
    readonly closedUnixTime: number;
}
