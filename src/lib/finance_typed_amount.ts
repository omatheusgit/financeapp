// The amount typed on the device keyboard, which only gives digits: they fill the cents first, as the
// currency has them (3500 is 35,00 in reais and 3.500 in yen). Amounts are kept in hundredths.
export function getTypedAmountDigits(amount: number, fraction: number): string {
    const digits = Math.trunc(Math.abs(amount) / unitOf(fraction));
    return digits ? digits.toString() : '';
}

// Undefined when the typed number goes past the largest amount. The keyboard has no minus sign, so
// the sign comes from the amount being edited (previous).
export function getTypedAmount(text: string, fraction: number, maxValue: number, previous: number = 0): number | undefined {
    const digits = text.replace(/\D/g, '');
    const amount = digits ? Number(digits) * unitOf(fraction) : 0;

    if (amount > maxValue) {
        return undefined;
    }

    return previous < 0 && amount ? -amount : amount;
}

// Hundredths that the last typed digit stands for.
function unitOf(fraction: number): number {
    return 10 ** (2 - Math.min(Math.max(fraction, 0), 2));
}
