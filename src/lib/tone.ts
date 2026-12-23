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

// For the generic selection lists: items are categories or accounts, anything else gets no badge.
export function getItemBadgeClass(iconType: string | undefined, item: unknown): string {
    let tone: BadgeTone;

    if (iconType === 'category') {
        tone = getCategoryTone((item as { type: CategoryType }).type);
    } else if (iconType === 'account') {
        tone = getAccountTone();
    } else {
        return '';
    }

    return `ebk-tone-badge ebk-tone-badge--xs ebk-tone--${tone}`;
}

// An entry without a category follows its own type.
export function getTransactionTone(categoryType: CategoryType | undefined, transactionType: number): BadgeTone {
    if (categoryType !== undefined) {
        return getCategoryTone(categoryType);
    }

    return transactionType === TransactionType.Transfer ? 'slate' : 'primary';
}
