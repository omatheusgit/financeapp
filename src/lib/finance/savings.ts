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

// The CDI is published one business day late and long holidays leave a few days without it; past
// this many days the estimate has really stopped growing.
export const RATE_STALE_DAYS = 7;

/**
 * Whether the latest rate used ("YYYY-MM-DD") is too old for the estimate to still be growing.
 */
export function isRateStale(rateDate: string, now: Date): boolean {
    const [year, month, day] = rateDate.split('-').map(Number);

    if (!year || !month || !day) {
        return false;
    }

    const today = Date.UTC(now.getFullYear(), now.getMonth(), now.getDate());

    return today - Date.UTC(year, month - 1, day) > RATE_STALE_DAYS * 86400000;
}

/**
 * Sums the estimated yield, not yet recorded, of the boxes on the given accounts in one currency.
 * Net worth only counts recorded balances, so the screen says how much is left out.
 */
export function sumEstimatedYield(
    boxes: readonly { accountId: string, currency: string, pendingYield: number }[],
    currency: string,
    accountIds: ReadonlySet<string>
): number {
    return boxes.filter(box => box.currency === currency && accountIds.has(box.accountId))
        .reduce((sum, box) => sum + box.pendingYield, 0);
}

export const SAVINGS_ASSET_CLASSES = ['reserve', 'fixed_income', 'variable_income'] as const;

export interface YieldByClass {
    // "YYYY-MM", oldest first.
    readonly months: string[];
    // Centavos per month (confirmed plus estimated), one list per asset class, same order as months.
    readonly series: Record<typeof SAVINGS_ASSET_CLASSES[number], number[]>;
}

/**
 * Sums the yield of the savings boxes by month and asset class, like the spreadsheet "Investimento"
 * tab: the closed months of every box plus the current month from the boxes' running yield, unless
 * that month is already closed. A month with no yield at all is left out. Boxes with an unknown
 * class count as reserve.
 */
export function buildYieldByClass(
    closed: readonly { accountId: string, month: string, confirmed: number, estimated: number }[],
    boxes: readonly { accountId: string, assetClass: string, monthYield: number }[],
    currentMonth: string
): YieldByClass {
    const classOf = new Map<string, typeof SAVINGS_ASSET_CLASSES[number]>();

    for (const box of boxes) {
        classOf.set(box.accountId, (SAVINGS_ASSET_CLASSES as readonly string[]).includes(box.assetClass) ? box.assetClass as typeof SAVINGS_ASSET_CLASSES[number] : 'reserve');
    }

    const totals = new Map<string, Record<typeof SAVINGS_ASSET_CLASSES[number], number>>();
    const add = (month: string, assetClass: typeof SAVINGS_ASSET_CLASSES[number], amount: number): void => {
        const item = totals.get(month) ?? { reserve: 0, fixed_income: 0, variable_income: 0 };
        item[assetClass] += amount;
        totals.set(month, item);
    };

    const closedMonths = new Set<string>();

    for (const row of closed) {
        closedMonths.add(row.month);
        add(row.month, classOf.get(row.accountId) ?? 'reserve', row.confirmed + row.estimated);
    }

    if (!closedMonths.has(currentMonth)) {
        for (const box of boxes) {
            add(currentMonth, classOf.get(box.accountId) ?? 'reserve', box.monthYield);
        }
    }

    const months = [...totals.keys()]
        .filter(month => totals.get(month) && SAVINGS_ASSET_CLASSES.some(key => totals.get(month)![key] !== 0))
        .sort();

    return {
        months,
        series: {
            reserve: months.map(month => totals.get(month)!.reserve),
            fixed_income: months.map(month => totals.get(month)!.fixed_income),
            variable_income: months.map(month => totals.get(month)!.variable_income)
        }
    };
}

type Translate = (key: string, params?: Record<string, unknown>) => string;

/**
 * The plain-language answer to "when can I take this money out?" for one box, one paragraph per
 * line, shown behind the "i" of the card.
 */
export function getWithdrawalHelp(
    box: { taxKind: string, graceDays: number, maturityDate: string, liquidityDays: number, withdrawal: { rule: string } },
    tt: Translate,
    formatDate: (date: string) => string
): string {
    const rule = box.withdrawal.rule;
    const lines: string[] = [];

    switch (rule) {
        case 'savings':
            lines.push(tt('savingsHelpRuleSavings'));
            break;
        case 'daily':
            lines.push(tt('savingsHelpRuleDaily'));
            break;
        case 'grace':
            lines.push(tt('format.misc.savingsHelpRuleGrace', { days: box.graceDays }));
            break;
        case 'maturity':
            lines.push(tt('format.misc.savingsHelpRuleMaturity', { date: formatDate(box.maturityDate) }));
            break;
        default:
            lines.push(tt('savingsHelpRuleUnknown'));
    }

    if (box.taxKind === 'lci' || box.taxKind === 'lca') {
        lines.push(tt('savingsHelpMinimumTerm'));
    }

    if (box.liquidityDays > 0) {
        lines.push(tt('format.misc.savingsHelpSettlement', { days: box.liquidityDays }));
    }

    if (box.taxKind === 'ir_regressive' || box.taxKind === 'lci') {
        lines.push(tt('savingsHelpIof'));
    }

    if (box.taxKind === 'ir_regressive') {
        lines.push(tt('savingsHelpIr'));
    } else if (box.taxKind !== 'exempt') {
        lines.push(tt('savingsHelpIrLci'));
    }

    lines.push(tt('savingsHelpEstimate'));

    return lines.join('\n\n');
}
