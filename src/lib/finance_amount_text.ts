// Parses an amount typed on the phone ("1234", "1234,5", "1.234,56" or "1234.56") into centavos.
// Returns null when the text is not a plain non-negative amount. No floats are used for money.
export function parseAmountTextToCents(text: string): number | null {
    let value = (text ?? '').trim().replace(/\s/g, '');

    if (!value) {
        return null;
    }

    const lastComma = value.lastIndexOf(',');
    const lastDot = value.lastIndexOf('.');
    const decimalIndex = Math.max(lastComma, lastDot);
    let integerPart = value;
    let fractionPart = '';

    let decimalSeparator = '';

    // The last separator is the decimal one when 1 or 2 digits follow it; others group thousands.
    if (decimalIndex >= 0 && value.length - decimalIndex - 1 <= 2 && value.length - decimalIndex - 1 >= 1) {
        decimalSeparator = value.charAt(decimalIndex);
        integerPart = value.substring(0, decimalIndex);
        fractionPart = value.substring(decimalIndex + 1);
    }

    // Thousand separators group three digits with one kind of separator ("1.234.567"), never
    // start with a zero group and never reuse the decimal separator. "0,500" or "1.234,567"
    // are typos, not R$ 500,00 or R$ 1.234.567,00.
    if (!/^\d*$/.test(integerPart)) {
        const thousands = /^[1-9]\d{0,2}(\.\d{3})+$/.test(integerPart) ? '.' : /^[1-9]\d{0,2}(,\d{3})+$/.test(integerPart) ? ',' : '';

        if (!thousands || thousands === decimalSeparator) {
            return null;
        }
    }

    integerPart = integerPart.replace(/[.,]/g, '');
    value = integerPart || '0';

    if (!/^\d+$/.test(value) || !/^\d{0,2}$/.test(fractionPart) || value.length > 15) {
        return null;
    }

    return Number(value) * 100 + Number(fractionPart.padEnd(2, '0'));
}

// Same as parseAmountTextToCents, also accepting a leading minus sign (overdrawn account).
export function parseSignedAmountTextToCents(text: string): number | null {
    const value = (text ?? '').trim();
    const negative = value.startsWith('-');
    const cents = parseAmountTextToCents(negative ? value.substring(1) : value);

    if (cents === null) {
        return null;
    }

    return negative && cents !== 0 ? -cents : cents;
}
