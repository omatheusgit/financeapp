// What the parts of the "Guardar" screen (SavePage.vue) share.

import type { SavingsAssetClass, SavingsRedeemRule, SavingsTaxKind, SavingsYieldKind } from '@/models/finance_savings.ts';

import { percentToBasisPoints } from '@/lib/finance/savings.ts';

export interface JarFields {
    yieldKind: SavingsYieldKind;
    rate: string;
    taxKind: SavingsTaxKind;
    assetClass: SavingsAssetClass;
    liquidityDays: number;
    redeemRule: SavingsRedeemRule;
    graceDays: number;
    maturityDate: string;
}

type Translate = (key: string) => string;

export function emptyJarFields(): JarFields {
    return { yieldKind: 'cdi_percent', rate: '100', taxKind: 'ir_regressive', assetClass: 'reserve', liquidityDays: 0, redeemRule: 'unknown', graceDays: 0, maturityDate: '' };
}

export function canSaveJarFields(f: JarFields): boolean {
    if (f.taxKind !== 'exempt') {
        if (f.redeemRule === 'grace' && !(Number.isInteger(f.graceDays) && f.graceDays >= 1 && f.graceDays <= 3650)) {
            return false;
        }
        if (f.redeemRule === 'maturity' && !f.maturityDate) {
            return false;
        }
    }

    const rate = percentToBasisPoints(f.rate);
    return (f.yieldKind === 'none' || (rate > 0 && rate <= 100000))
        && Number.isInteger(f.liquidityDays) && f.liquidityDays >= 0 && f.liquidityDays <= 3650;
}

export function toJarRequest(f: JarFields) {
    return {
        yieldKind: f.yieldKind,
        yieldRateBp: f.yieldKind === 'none' ? 0 : percentToBasisPoints(f.rate),
        taxKind: f.taxKind,
        assetClass: f.assetClass,
        liquidityDays: f.liquidityDays,
        redeemRule: f.redeemRule,
        graceDays: f.redeemRule === 'grace' ? f.graceDays : 0,
        maturityDate: f.redeemRule === 'maturity' ? f.maturityDate : ''
    };
}

export function getTaxKindOptions(tt: Translate): { value: SavingsTaxKind, title: string }[] {
    return [
        { value: 'ir_regressive', title: tt('savingsTaxIrRegressive') },
        { value: 'exempt', title: tt('savingsTaxExempt') },
        { value: 'lci', title: tt('savingsTaxLci') },
        { value: 'lca', title: tt('savingsTaxLca') }
    ];
}

export function getAssetClassOptions(tt: Translate): { value: SavingsAssetClass, title: string }[] {
    return [
        { value: 'reserve', title: tt('savingsClassReserve') },
        { value: 'fixed_income', title: tt('savingsClassFixedIncome') },
        { value: 'variable_income', title: tt('savingsClassVariableIncome') }
    ];
}

export function centsToText(cents: number): string {
    return cents ? (cents / 100).toFixed(2).replace('.', ',') : '';
}

export function todayDate(): string {
    const d = new Date();
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}
