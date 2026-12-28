// How the quick entry names the account of a movement. A card expense does not leave a bank
// account: it goes to the statement, and a transfer into a card pays it.
import { AccountCategory } from '@/core/account.ts';
import { TransactionType } from '@/core/transaction.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import type { BigDecimal } from '@/core/numeral.ts';
import type { Account } from '@/models/account.ts';

export function getEntryAccountLabel(type: TransactionType, isDestination: boolean, account?: Account): string {
    const isCard = account?.category === AccountCategory.CreditCard.type;

    if (isDestination) {
        return isCard ? 'Pays the card' : 'Goes to';
    }

    if (type === TransactionType.Income) {
        return isCard ? 'Refunded to card' : 'Enters';
    }

    if (type === TransactionType.Expense && isCard) {
        return 'On card';
    }

    return 'Leaves';
}

// A card shows what is owed on it, not a negative balance.
export function getEntryAccountBalance(account: Account): { textKey?: string, amount: BigDecimal } {
    const balance = parseBigDecimal(account.balance);

    if (account.category !== AccountCategory.CreditCard.type) {
        return { amount: balance };
    }

    if (balance.isPositive()) {
        return { textKey: 'format.misc.entryCardCredit', amount: balance };
    }

    return { textKey: 'format.misc.entryCardOwed', amount: balance.isZero() ? balance : balance.negate() };
}
