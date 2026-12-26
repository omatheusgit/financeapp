// Helpers for forms and totals that depend on linked accounts.

interface Identified {
    readonly id: string;
}

// The options of a select, plus the account the record already points to when it is no longer listed
// (for example after being hidden), so the form shows its name instead of the raw id.
export function withLinkedAccount<T extends Identified>(visible: T[], linkedId: string | null | undefined, all: Record<string, T>): T[] {
    const linked = linkedId && !visible.some(account => account.id === linkedId) ? all[linkedId] : undefined;
    return linked ? [...visible, linked] : visible;
}

export function sumByCurrency(items: { currency: string, amount: number }[]): { currency: string, amount: number }[] {
    const totals = new Map<string, number>();

    for (const item of items) {
        totals.set(item.currency, (totals.get(item.currency) ?? 0) + item.amount);
    }

    return [...totals].map(([currency, amount]) => ({ currency, amount }));
}
