// Monthly spending limits per category (pkg/finance/limits). Amounts are integers in centavos.

export interface CategoryLimitAverageResponse {
    readonly amount: number; // centavos
    readonly months: number;
}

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
    // Reference comparison (issue #94), only for primary categories that match a reference group.
    readonly referenceGroup?: string;
    readonly referencePercent?: number;
    readonly sharePercent?: number;
    readonly limitSharePercent?: number;
    readonly comparison?: 'above' | 'below' | 'aligned';
}

export interface CategoryLimitMonthStatusResponse {
    readonly year: number;
    readonly month: number;
    readonly items: CategoryLimitStatusItem[];
    readonly otherCurrencyExcluded: boolean;
    readonly totalSpent?: number;
    readonly referenceSource?: string;
    readonly referenceDate?: string;
}
