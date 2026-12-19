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

    // The last separator is the decimal one when 1 or 2 digits follow it; others group thousands.
    if (decimalIndex >= 0 && value.length - decimalIndex - 1 <= 2 && value.length - decimalIndex - 1 >= 1) {
        integerPart = value.substring(0, decimalIndex);
        fractionPart = value.substring(decimalIndex + 1);
    }

    // Thousand separators must group three digits ("1.234.567"), never anything else.
    if (!/^\d*$/.test(integerPart) && !/^\d{1,3}([.,]\d{3})+$/.test(integerPart)) {
        return null;
    }

    integerPart = integerPart.replace(/[.,]/g, '');
    value = integerPart || '0';

    if (!/^\d+$/.test(value) || !/^\d{0,2}$/.test(fractionPart) || value.length > 15) {
        return null;
    }

    return Number(value) * 100 + Number(fractionPart.padEnd(2, '0'));
}
