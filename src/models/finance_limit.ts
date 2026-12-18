// Monthly spending limits per category (pkg/finance/limits). Amounts are integers in centavos.

export type CategoryLimitLevel = 'ok' | 'warning' | 'over';

export interface CategoryLimitResponse {
    readonly id: string;
    readonly categoryId: string;
    readonly amount: number;
    readonly validFromYear: number;
    readonly validFromMonth: number;
}

export interface CategoryLimitSaveRequest {
    readonly categoryId: string;
    readonly amount: number;
    readonly validFromYear: number;
    readonly validFromMonth: number;
}

export interface CategoryLimitModifyRequest {
    readonly id: string;
    readonly amount: number;
    readonly validFromYear: number;
    readonly validFromMonth: number;
}

export interface CategoryLimitDeleteRequest {
    readonly id: string;
    readonly allVersions: boolean;
}

export interface CategoryLimitStatusItem {
    readonly limitId: string;
    readonly categoryId: string;
    readonly parentCategoryId: string;
    readonly validFromYear: number;
    readonly validFromMonth: number;
    readonly limit: number;
    readonly spent: number;
    readonly remaining: number;
    readonly percent: number;
    readonly level: CategoryLimitLevel;
}

export interface CategoryLimitMonthStatusResponse {
    readonly year: number;
    readonly month: number;
    readonly items: CategoryLimitStatusItem[];
    readonly otherCurrencyExcluded: boolean;
}
