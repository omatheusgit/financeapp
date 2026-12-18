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
