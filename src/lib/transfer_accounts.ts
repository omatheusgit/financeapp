import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';

export interface TransferSides {
    sourceAccountId: string;
    destinationAccountId: string;
}

// When both sides of a new transfer are the same account: a credit card stays as the
// destination (the card is being paid) and the money comes from another account; any other
// account stays as the source and another one becomes the destination.
export function separateTransferAccounts(sides: TransferSides, accounts: Account[]): void {
    if (!sides.sourceAccountId || sides.sourceAccountId !== sides.destinationAccountId) {
        return;
    }

    const isCard = (account: Account) => account.category === AccountCategory.CreditCard.type;
    const current = accounts.find(account => account.id === sides.sourceAccountId);
    const other = accounts.find(account => account.id !== sides.sourceAccountId && !isCard(account));

    if (current && isCard(current) && other) {
        sides.sourceAccountId = other.id;
    } else {
        sides.destinationAccountId = other?.id ?? accounts.find(account => account.id !== sides.sourceAccountId)?.id ?? '';
    }
}

// The account a new transfer leaves when only its destination is known: the preferred one, else
// any other that is not a credit card, else none.
export function transferSourceFor(destinationAccountId: string, accounts: Account[], preferredAccountId?: string): string {
    const others = accounts.filter(account => account.id !== destinationAccountId && account.category !== AccountCategory.CreditCard.type);

    return (others.find(account => account.id === preferredAccountId) ?? others[0])?.id ?? '';
}

// Money does not come in on a credit card (a refund is the exception, chosen by hand), but the
// form starts on the last used account, often a card. A new income moves to another account.
export function moveIncomeOffCard(entry: { sourceAccountId: string }, accounts: Account[], preferredAccountId?: string): void {
    const isCard = (account?: Account) => account?.category === AccountCategory.CreditCard.type;

    if (!isCard(accounts.find(account => account.id === entry.sourceAccountId))) {
        return;
    }

    const preferred = accounts.find(account => account.id === preferredAccountId && !isCard(account));
    const other = preferred ?? accounts.find(account => !isCard(account));

    if (other) {
        entry.sourceAccountId = other.id;
    }
}
