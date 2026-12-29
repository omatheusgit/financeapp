// Mirrors pkg/finance/installments/split.go so the form preview matches what the server creates.

export const MAX_INSTALLMENT_COUNT = 360;

// The server appends " NNN/NNN" to the description in a 255-character comment.
export const MAX_INSTALLMENT_DESCRIPTION_LENGTH = 245;

/**
 * Splits a total in centavos into count installments. The first (total % count)
 * installments get one extra centavo, so the parts always add up to the total.
 * Returns an empty array for invalid input.
 */
export function getInstallmentSplit(totalCents: number, count: number): number[] {
    if (!Number.isInteger(totalCents) || !Number.isInteger(count) || totalCents <= 0 || count < 1 || count > MAX_INSTALLMENT_COUNT) {
        return [];
    }

    const base = Math.floor(totalCents / count);
    const rest = totalCents % count;
    const parts: number[] = [];

    for (let i = 0; i < count; i++) {
        parts.push(i < rest ? base + 1 : base);
    }

    return parts;
}

/** Whether the form asks for the price of the whole purchase or of one installment. */
export type InstallmentAmountMode = 'total' | 'installment';

/**
 * Turns "installment 6 of 12, 200.00 each" into what the server stores: the total of the
 * purchase and how many installments are already paid. Returns null for invalid input.
 */
export function getPurchaseFromInstallment(installmentCents: number, count: number, nextNumber: number): { totalAmount: number, alreadyPaid: number, remaining: number } | null {
    if (!Number.isInteger(installmentCents) || !Number.isInteger(count) || !Number.isInteger(nextNumber)
        || installmentCents <= 0 || count < 1 || count > MAX_INSTALLMENT_COUNT || nextNumber < 1 || nextNumber > count) {
        return null;
    }

    return {
        totalAmount: installmentCents * count,
        alreadyPaid: nextNumber - 1,
        remaining: count - nextNumber + 1
    };
}

// Used when the chosen account is not a card with its days set.
export const DEFAULT_INSTALLMENT_DUE_DAY = 10;

/** The due day a new purchase starts with: the card's own day, or the default. */
export function getDefaultInstallmentDueDay(accountId: string, cards: readonly { accountId: string, configured: boolean, dueDay: number }[]): number {
    const card = cards.find(item => item.accountId === accountId);
    return card && card.configured && card.dueDay > 0 ? card.dueDay : DEFAULT_INSTALLMENT_DUE_DAY;
}
