// Money that does not exist cannot be saved into a goal or a box.

/** How much the account lacks to give this amount away, in cents; 0 when it has it. */
export function missingAmount(balance: string | number | undefined, amount: number): number {
    const short = amount - Number(balance ?? 0);

    return short > 0 ? short : 0;
}

/** An account you own money in cannot really be below zero: it asks to be checked. */
export function isNegativeAsset(account: { readonly isAsset?: boolean, readonly balance: string }): boolean {
    return !!account.isAsset && Number(account.balance) < 0;
}
