// Money that does not exist cannot be saved into a goal or a box.
import { AccountCategory } from '@/core/account.ts';

/** How much the account lacks to give this amount away, in cents; 0 when it has it. */
export function missingAmount(balance: string | number | undefined, amount: number): number {
    const short = amount - Number(balance ?? 0);

    return amount > 0 && short > 0 ? short : 0;
}

interface Source {
    readonly id: string;
    readonly category: number;
    readonly currency: string;
    readonly balance: string;
    readonly isAsset?: boolean;
}

/**
 * The account a transfer can bring the missing money from: the one with most money, never a card
 * or a savings box. Empty when no account has any.
 */
export function transferSource(accounts: readonly Source[], destination: Source): string {
    const candidates = accounts.filter(account => account.id !== destination.id && account.currency === destination.currency
        && !!account.isAsset && account.category !== AccountCategory.SavingsBox.type && AccountCategory.countsInNetWorth(account.category) && Number(account.balance) > 0);

    return candidates.sort((a, b) => Number(b.balance) - Number(a.balance))[0]?.id ?? '';
}

/** An account you own money in cannot really be below zero: it asks to be checked. */
export function isNegativeAsset(account: { readonly isAsset?: boolean, readonly balance: string }): boolean {
    return !!account.isAsset && Number(account.balance) < 0;
}
