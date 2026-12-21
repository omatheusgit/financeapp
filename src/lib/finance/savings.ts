// Helpers for savings boxes (pkg/finance/savings).

/**
 * Formats a percentage rate computed by the server (0.5234 -> "0,52"), two decimals.
 */
export function formatRatePercent(value: number): string {
    return value.toFixed(2).replace('.', ',');
}

/**
 * Converts a percentage typed by the owner (e.g. "102" or "12,5") to basis points
 * (10200, 1250). Returns -1 when the text is not a number with at most two decimals.
 */
export function percentToBasisPoints(text: string): number {
    const normalized = text.trim().replace(',', '.');

    if (!/^\d{1,4}(\.\d{1,2})?$/.test(normalized)) {
        return -1;
    }

    const [whole, decimals = ''] = normalized.split('.');

    return Number(whole) * 100 + Number(decimals.padEnd(2, '0'));
}

/**
 * Formats basis points as a percentage for an input field: 10200 -> "102", 1250 -> "12,5".
 */
export function basisPointsToPercent(bp: number): string {
    if (!Number.isInteger(bp) || bp < 0) {
        return '';
    }

    const whole = Math.floor(bp / 100);
    const decimals = String(bp % 100).padStart(2, '0').replace(/0+$/, '');

    return decimals ? `${whole},${decimals}` : String(whole);
}
