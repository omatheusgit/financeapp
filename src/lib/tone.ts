import { CategoryType } from '@/core/category.ts';
import { TransactionType } from '@/core/transaction.ts';

// Badge color rule: primary is what you earn or spend, slate is where the money is or passes through.
// The color comes from the type only, never from the id, the amount, the name or the list position.
export type BadgeTone = 'primary' | 'slate';

export function getCategoryTone(type: CategoryType): BadgeTone {
    return type === CategoryType.Transfer ? 'slate' : 'primary';
}

// Accounts, cards, savings and pots without a brand logo.
export function getAccountTone(): BadgeTone {
    return 'slate';
}

// An entry without a category follows its own type.
export function getTransactionTone(categoryType: CategoryType | undefined, transactionType: number): BadgeTone {
    if (categoryType !== undefined) {
        return getCategoryTone(categoryType);
    }

    return transactionType === TransactionType.Transfer ? 'slate' : 'primary';
}
