// Rules of the dividends ("Proventos") screens, computer and phone (pkg/finance/investments,
// ADR-0048). The app only keeps what the person typed: nothing here ranks or suggests.
import type { InvestmentDividend, InvestmentDividendMonth, InvestmentDividendStatus } from '@/models/finance_investment.ts';
import { parseInvestmentAmount } from '@/lib/finance/investments.ts';

export interface DividendMonthGroup {
    // "YYYY-MM"
    readonly month: string;
    readonly dividends: InvestmentDividend[];
}

export interface DividendAgenda {
    // soonest first, overdue ones on top
    readonly expected: InvestmentDividend[];
    // newest month first, newest day first
    readonly received: DividendMonthGroup[];
}

export function toDividendAgenda(dividends: readonly InvestmentDividend[]): DividendAgenda {
    const expected = dividends.filter(dividend => dividend.status === 'expected').sort((a, b) => a.date.localeCompare(b.date));
    const received: DividendMonthGroup[] = [];

    for (const dividend of dividends.filter(dividend => dividend.status === 'received').sort((a, b) => b.date.localeCompare(a.date))) {
        const month = dividend.date.substring(0, 7);
        const last = received[received.length - 1];

        if (last?.month === month) {
            last.dividends.push(dividend);
        } else {
            received.push({ month, dividends: [dividend] });
        }
    }

    return { expected, received };
}

export interface DividendBar {
    // "YYYY-MM"
    readonly month: string;
    readonly total: number;
    // percent of the highest month
    readonly height: number;
    // whether the axis names this month: every third one, counting back from the current one
    readonly labelled: boolean;
}

export function toDividendBars(months: readonly InvestmentDividendMonth[]): { highest: number, bars: DividendBar[] } {
    const highest = Math.max(0, ...months.map(month => month.total));

    return {
        highest,
        bars: months.map((month, index) => ({
            month: `${month.year}-${String(month.month).padStart(2, '0')}`,
            total: month.total,
            height: highest ? month.total * 100 / highest : 0,
            labelled: (months.length - 1 - index) % 3 === 0
        }))
    };
}

export interface DividendFields {
    // the holding
    accountId: string;
    amountText: string;
    // "YYYY-MM-DD"
    date: string;
    // account id, or "0" for outside the app
    toAccountId: string;
    status: InvestmentDividendStatus;
}

// Why the typed dividend cannot be saved, as a locale key; '' when it can.
export function dividendFieldError(fields: DividendFields, today: string): string {
    const amount = parseInvestmentAmount(fields.amountText);

    if (amount === null) {
        return 'Type a valid amount';
    }

    return fields.status === 'received' && fields.date > today ? 'investments.dividends.futureDate' : '';
}

export function canSaveDividend(fields: DividendFields, today: string): boolean {
    return !!fields.accountId && !!fields.date && !!fields.toAccountId
        && (parseInvestmentAmount(fields.amountText) ?? 0) > 0 && !dividendFieldError(fields, today);
}

// What typing the dividend does to the money, as a locale key.
export function dividendNoteKey(status: InvestmentDividendStatus, toAccountId: string): string {
    if (status === 'expected') {
        return 'investments.dividends.noteExpected';
    }

    return toAccountId === '0' ? 'investments.dividends.noteOutside' : 'investments.dividends.noteIncome';
}

// Only a received dividend with an entry takes money out of an account when deleted.
export function dividendDeleteKey(dividend: Pick<InvestmentDividend, 'status' | 'transactionId'>): string {
    return dividend.status === 'received' && dividend.transactionId !== '0'
        ? 'investments.dividends.deleteIncome' : 'investments.dividends.deleteNothing';
}

// The server refusals that need plainer words on this screen, as a locale key; '' for the others.
export function dividendErrorKey(errorMessage: string | undefined): string {
    switch (errorMessage) {
        case 'choose an income category for the yield':
            return 'investments.dividends.noCategory';
        case 'cannot add transaction before balance modification transaction':
            return 'investments.dividends.beforeOpening';
        default:
            return '';
    }
}
