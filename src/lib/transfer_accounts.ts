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
