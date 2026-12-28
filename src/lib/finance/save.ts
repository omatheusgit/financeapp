// The "Guardar" screen: goals and savings boxes in one list (ADR-0022, ADR-0023).

import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

import { AccountCategory } from '@/core/account.ts';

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

    return { items: [...goalItems, ...jarItems], done: goals.filter(goal => goal.status === 'done') };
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
