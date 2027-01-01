// The "Guardar" screen: goals and savings boxes in one list (ADR-0022, ADR-0023).

import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsAssetClass, SavingsBoxResponse, SavingsRedeemRule, SavingsTaxKind, SavingsYieldKind } from '@/models/finance_savings.ts';

import { AccountCategory } from '@/core/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import { percentToBasisPoints } from '@/lib/finance/savings.ts';

export interface GoalShare {
    readonly goalId: string;
    readonly name: string;
    readonly amount: number;
}

export type SaveItem =
    { readonly kind: 'goal', readonly key: string, readonly goal: GoalResponse, readonly box?: SavingsBoxResponse } |
    { readonly kind: 'jar', readonly key: string, readonly box: SavingsBoxResponse, readonly shares: GoalShare[] };

export interface SaveList {
    // active goals (closest date first), then the savings boxes that are not one goal's alone
    readonly items: SaveItem[];
    readonly done: GoalResponse[];
    readonly archived: GoalResponse[];
}

// Where the money of a new or edited goal stays; '' until the person picks one.
export type GoalPlaceChoice = '' | 'newJar' | 'jar' | 'account' | 'pending';

// The goal shows the value of its own savings box.
export function ownsJar(goal: GoalResponse): boolean {
    return goal.status === 'active' && goal.progress?.source === 'jar';
}

export function getPlaceShares(goals: readonly GoalResponse[], accountId: string): GoalShare[] {
    return goals.filter(goal => goal.status === 'active' && !ownsJar(goal))
        .flatMap(goal => (goal.places ?? []).filter(place => place.accountId === accountId)
            .map(place => ({ goalId: goal.id, name: goal.name, amount: place.amount })));
}

export function buildSaveList(goals: readonly GoalResponse[], boxes: readonly SavingsBoxResponse[]): SaveList {
    const deadline = (goal: GoalResponse): number => goal.targetUnixTime || Number.MAX_SAFE_INTEGER;
    const owned = new Set<string>();

    const goalItems: SaveItem[] = goals.filter(goal => goal.status === 'active')
        .sort((a, b) => deadline(a) - deadline(b))
        .map(goal => {
            const box = ownsJar(goal) ? boxes.find(item => item.accountId === goal.accountId) : undefined;

            if (box) {
                owned.add(box.accountId);
            }

            return { kind: 'goal', key: `goal-${goal.id}`, goal, box };
        });

    const jarItems: SaveItem[] = boxes.filter(box => !owned.has(box.accountId))
        .map(box => ({ kind: 'jar', key: `jar-${box.accountId}`, box, shares: getPlaceShares(goals, box.accountId) }));

    return { items: [...goalItems, ...jarItems], done: goals.filter(goal => goal.status === 'done'), archived: goals.filter(goal => goal.status === 'archived') };
}

// Money enters and leaves a box only by a real movement, so the person says where it comes from or
// goes to: by default the account the box was made from.
type JarMoney = { accountId: string, currency: string, parentAccountId?: string };
type JarEntry = { type: number, accountId: string, destinationAccountId?: string };

type OtherAccount = { id: string, currency: string, category: number, isAsset?: boolean };

// A card or a meal voucher is never the other side: a box keeps real money.
function getOtherSide(box: JarMoney, accounts: readonly OtherAccount[]): string | undefined {
    const usable = accounts.filter(account => account.id !== box.accountId && account.currency === box.currency
        && !!account.isAsset && AccountCategory.countsInNetWorth(account.category));

    return (usable.find(account => account.id === box.parentAccountId) ?? usable[0])?.id;
}

export function getJarEntry(box: JarMoney, accounts: readonly OtherAccount[]): JarEntry {
    const from = getOtherSide(box, accounts);

    return from ? { type: TransactionType.Transfer, accountId: from, destinationAccountId: box.accountId }
        : { type: TransactionType.Income, accountId: box.accountId };
}

export function getJarWithdrawal(box: JarMoney, accounts: readonly OtherAccount[]): JarEntry {
    const to = getOtherSide(box, accounts);

    return to ? { type: TransactionType.Transfer, accountId: box.accountId, destinationAccountId: to }
        : { type: TransactionType.Expense, accountId: box.accountId };
}

// Each savings box once; goals are never added to it.
export function getJarTotal(boxes: readonly SavingsBoxResponse[], currency: string): number {
    return boxes.filter(box => box.currency === currency).reduce((sum, box) => sum + box.expected, 0);
}

// How the other active goals use a savings box: one of them may hold all of it.
export function getJarUse(goals: readonly GoalResponse[], accountId: string, goalId: string): { owner?: GoalResponse, shared: boolean } {
    const others = goals.filter(goal => goal.id !== goalId && goal.status === 'active');
    const owner = others.find(goal => ownsJar(goal) && goal.accountId === accountId);
    const shared = others.some(goal => goal.accountId === accountId || !!goal.places?.some(place => place.accountId === accountId));

    return { owner, shared };
}

// A goal without a place takes no value. What an old goal already had stays as it is.
export function isAmountWithoutPlace(choice: GoalPlaceChoice, amount: number, previous: number): boolean {
    return choice === 'pending' && amount > 0 && amount !== previous;
}

// Money in these accounts counts as money to spend, so what is noted for goals there is taken off it.
export function isSpendableCategory(category: number): boolean {
    return category === AccountCategory.Cash.type || category === AccountCategory.CheckingAccount.type || category === AccountCategory.VirtualAccount.type;
}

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

// The first question of a savings box: the investment, or that it does not yield by itself.
export type JarKind = SavingsTaxKind | 'none';

export function getJarKind(f: JarFields): JarKind {
    return f.yieldKind === 'none' ? 'none' : f.taxKind;
}

// Answers that stop applying are cleared, so nothing hidden is saved or blocks saving.
export function setJarKind(f: JarFields, kind: JarKind): JarFields {
    const cleared = { ...f, redeemRule: 'unknown' as const, graceDays: 0, maturityDate: '', liquidityDays: 0 };

    if (kind === 'none') {
        return { ...cleared, yieldKind: 'none' };
    }

    const yielding: JarFields = { ...f, taxKind: kind, yieldKind: f.yieldKind === 'none' ? 'cdi_percent' : f.yieldKind, rate: f.rate || '100' };
    // poupança pays out at any time and yields by law; the server only needs some rate stored
    return kind === 'exempt' ? { ...cleared, taxKind: kind, yieldKind: 'cdi_percent', rate: '100' } : yielding;
}

// Poupança yields what the law says and a box that does not yield has no rate: nothing to choose.
export function asksRate(f: { readonly yieldKind: SavingsYieldKind, readonly taxKind: SavingsTaxKind }): boolean {
    return f.yieldKind !== 'none' && f.taxKind !== 'exempt';
}

export function asksRedeemRule(f: JarFields): boolean {
    return asksRate(f);
}

// Days to arrive only mean something once it is known that the money can leave.
export function showsLiquidityDays(f: JarFields): boolean {
    return (asksRedeemRule(f) && f.redeemRule !== 'unknown') || f.liquidityDays > 0;
}

export function getJarKindOptions(tt: Translate): { value: JarKind, title: string }[] {
    return [...getTaxKindOptions(tt), { value: 'none', title: tt('save.kindNone') }];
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
