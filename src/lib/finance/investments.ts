// Rules of the investments screens, computer and phone (pkg/finance/investments). The app only
// keeps what the person typed: it never ranks or recommends a product (ADR-0041).
import type {
    InvestmentCreateRequest,
    InvestmentDetailsRequest,
    InvestmentIndexer,
    InvestmentLiquidity,
    InvestmentResponse,
    InvestmentType
} from '@/models/finance_investment.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { basisPointsToPercent, percentToBasisPoints } from '@/lib/finance/savings.ts';

export const MAX_RATE_BP = 100000;
export const QUANTITY_SCALE = 1000000;
const MAX_QUANTITY_MICRO = 1000000000 * QUANTITY_SCALE;

export interface InvestmentTypeInfo {
    readonly type: InvestmentType;
    // locale keys
    readonly name: string;
    readonly hint: string;
    // how the type works, for its "i"; never advice
    readonly tip: string;
    readonly color: string;
    // which optional fields the form asks
    readonly indexers: readonly InvestmentIndexer[];
    readonly maturity: boolean;
    readonly liquidity: boolean;
    readonly quantity: boolean;
}

function typeInfo(type: InvestmentType, color: string, fields: Partial<InvestmentTypeInfo>): InvestmentTypeInfo {
    return {
        type, color,
        name: `investments.type.${type}`,
        hint: `investments.typeHint.${type}`,
        tip: `investments.typeTip.${type}`,
        indexers: [], maturity: false, liquidity: false, quantity: false,
        ...fields
    };
}

// The order is fixed and says nothing about which is better.
export const INVESTMENT_TYPES: readonly InvestmentTypeInfo[] = [
    typeInfo('cdb', '2f4cc0', { indexers: ['cdi_percent', 'fixed', 'ipca_plus'], maturity: true, liquidity: true }),
    typeInfo('lci_lca', '3c946b', { indexers: ['cdi_percent', 'fixed', 'ipca_plus'], maturity: true, liquidity: true }),
    typeInfo('treasury', '2d93a8', { indexers: ['selic', 'ipca_plus', 'fixed'], maturity: true, liquidity: true }),
    typeInfo('fund', 'e5a92c', { liquidity: true }),
    typeInfo('fii', 'c67c4e', { quantity: true }),
    typeInfo('etf', 'df7890', { quantity: true }),
    typeInfo('other', '8e8e93', { maturity: true, liquidity: true })
];

export function getInvestmentType(type: string): InvestmentTypeInfo {
    return INVESTMENT_TYPES.find(item => item.type === type) ?? INVESTMENT_TYPES[INVESTMENT_TYPES.length - 1] as InvestmentTypeInfo;
}

// The same rule as the server (Details.WithdrawableWithinADay): a FII or ETF never counts, and
// without daily liquidity only a maturity date already reached frees the money.
export function isWithdrawable(holding: Pick<InvestmentDetailsRequest, 'type' | 'liquidity' | 'maturityDate'>, today: string): boolean {
    if (holding.type === 'fii' || holding.type === 'etf') {
        return false;
    }

    return holding.liquidity === 'daily' || (!!holding.maturityDate && holding.maturityDate <= today);
}

// Quotas can be sold even when their value was noted as zero.
export function canRedeem(holding: Pick<InvestmentResponse, 'value' | 'quantityMicro'>): boolean {
    return holding.value > 0 || holding.quantityMicro > 0;
}

export interface InvestmentShare {
    readonly type: InvestmentType;
    readonly value: number;
    // whole percent of the total
    readonly percent: number;
}

export interface InvestmentSummary {
    readonly value: number;
    readonly invested: number;
    readonly result: number;
    readonly available: number;
    readonly locked: number;
    // largest first
    readonly byType: InvestmentShare[];
    readonly lastValueUnixTime: number;
    // holdings in another currency, left out of the totals
    readonly otherCurrencies: number;
}

export function summarizeInvestments(holdings: readonly InvestmentResponse[], currency: string, today: string): InvestmentSummary {
    const counted = holdings.filter(holding => holding.currency === currency);
    const values = new Map<InvestmentType, number>();
    let value = 0, invested = 0, available = 0, locked = 0, lastValueUnixTime = 0;

    for (const holding of counted) {
        // money below zero is not a holding the person can have; it does not take from the others
        const amount = Math.max(holding.value, 0);
        value += holding.value;
        invested += holding.invested;
        lastValueUnixTime = Math.max(lastValueUnixTime, holding.valueUnixTime);
        values.set(holding.type, (values.get(holding.type) ?? 0) + amount);

        if (isWithdrawable(holding, today)) {
            available += holding.value;
        } else {
            locked += holding.value;
        }
    }

    const total = [...values.values()].reduce((sum, amount) => sum + amount, 0);
    const byType = [...values.entries()]
        .filter(([, amount]) => amount > 0)
        .map(([type, amount]) => ({ type, value: amount, percent: Math.round(amount * 100 / total) }))
        .sort((a, b) => b.value - a.value);

    return { value, invested, result: value - invested, available, locked, byType, lastValueUnixTime, otherCurrencies: holdings.length - counted.length };
}

export interface InvestmentLine {
    // locale key
    readonly key: string;
    readonly count?: number;
    // centavos
    readonly amount?: number;
    readonly unixTime?: number;
}

// What Broto says about the screen: only what is on it, never advice or a comparison of products
// (ADR-0041). With the values hidden, no line carries an amount.
export function getBrotoLines(summary: InvestmentSummary, count: number, showAmounts: boolean): InvestmentLine[] {
    if (!count) {
        return [{ key: 'investments.broto.empty' }];
    }

    const lines: InvestmentLine[] = [{ key: count === 1 ? 'investments.broto.one' : 'investments.broto.many', count }];

    // the totals leave other currencies out, so there is nothing to tell without one in this currency
    if (showAmounts && count > summary.otherCurrencies) {
        lines.push({ key: 'investments.broto.available', amount: summary.available });
    }

    if (summary.lastValueUnixTime) {
        lines.push({ key: 'investments.broto.lastValue', unixTime: summary.lastValueUnixTime });
    }

    lines.push({ key: 'investments.broto.update' });
    return lines;
}

// Only one currency: amounts of different currencies do not compare.
export function largestHoldings(holdings: readonly InvestmentResponse[], count: number, currency: string): InvestmentResponse[] {
    return holdings.filter(holding => holding.currency === currency).sort((a, b) => b.value - a.value).slice(0, count);
}

// "10", "0,5" or "1.234,25" quotas in millionths; 0 when empty, null when not a quantity.
export function parseQuantityMicro(text: string): number | null {
    const value = text.trim();

    if (!value) {
        return 0;
    }

    if (!/^(\d{1,10}|[1-9]\d{0,2}(\.\d{3})+)(,\d{1,6})?$/.test(value)) {
        return null;
    }

    const [whole, decimals = ''] = value.replace(/\./g, '').split(',') as [string, string?];
    const micro = Number(whole) * QUANTITY_SCALE + Number(decimals.padEnd(6, '0'));

    return micro <= MAX_QUANTITY_MICRO ? micro : null;
}

export function formatQuantityMicro(micro: number): string {
    if (micro <= 0) {
        return '';
    }

    const whole = Math.floor(micro / QUANTITY_SCALE);
    const decimals = String(micro % QUANTITY_SCALE).padStart(6, '0').replace(/0+$/, '');

    return decimals ? `${whole},${decimals}` : String(whole);
}

// Average price of a quota, in centavos; null without quantity or amount.
export function averagePrice(invested: number, quantityMicro: number): number | null {
    return invested > 0 && quantityMicro > 0 ? Math.round(invested * QUANTITY_SCALE / quantityMicro) : null;
}

// Quantity times the price of one quota, in centavos rounded half up; null when it passes the
// largest amount. BigInt because the product passes what a number holds exactly.
export function quotaTotal(quantityMicro: number, priceCents: number): number | null {
    const scale = BigInt(QUANTITY_SCALE);
    const total = Number((BigInt(quantityMicro) * BigInt(priceCents) + scale / BigInt(2)) / scale);

    return total <= TRANSACTION_MAX_AMOUNT ? total : null;
}

// quotaTotal of two typed fields; null while either is empty or cannot be read.
export function typedQuotaTotal(quantityText: string, priceText: string): number | null {
    const quantityMicro = parseQuantityMicro(quantityText);
    const price = parseInvestmentAmount(priceText);

    return quantityMicro && price !== null && priceText.trim() ? quotaTotal(quantityMicro, price) : null;
}

export interface InvestmentFields {
    type: InvestmentType;
    name: string;
    institution: string;
    indexer: InvestmentIndexer;
    rate: string;
    maturityDate: string;
    liquidity: InvestmentLiquidity;
    quantity: string;
}

export function emptyInvestmentFields(type: InvestmentType = 'cdb'): InvestmentFields {
    return { type, name: '', institution: '', indexer: getInvestmentType(type).indexers[0] ?? 'none', rate: '', maturityDate: '', liquidity: 'unknown', quantity: '' };
}

export function fieldsOfHolding(holding: InvestmentResponse): InvestmentFields {
    return {
        type: holding.type,
        name: holding.name,
        institution: holding.institution,
        indexer: holding.indexer,
        rate: holding.rateBp ? basisPointsToPercent(holding.rateBp) : '',
        maturityDate: holding.maturityDate,
        liquidity: holding.liquidity,
        quantity: formatQuantityMicro(holding.quantityMicro)
    };
}

// Null when a typed rate or quantity cannot be read. Fields the type does not ask are cleared.
export function toInvestmentDetails(fields: InvestmentFields): InvestmentDetailsRequest | null {
    const info = getInvestmentType(fields.type);
    let indexer: InvestmentIndexer = info.indexers.includes(fields.indexer) ? fields.indexer : 'none';
    let rateBp = 0;

    if (indexer !== 'none' && fields.rate.trim()) {
        rateBp = percentToBasisPoints(fields.rate.replace('%', ''));

        if (rateBp < 0 || rateBp > MAX_RATE_BP) {
            return null;
        }
    }

    // the rate is optional on screen; without it these two say nothing
    if ((indexer === 'cdi_percent' || indexer === 'fixed') && rateBp === 0) {
        indexer = 'none';
    }

    const quantityMicro = info.quantity ? parseQuantityMicro(fields.quantity) : 0;

    if (quantityMicro === null) {
        return null;
    }

    return {
        type: fields.type,
        institution: fields.institution.trim(),
        indexer,
        rateBp,
        maturityDate: info.maturity ? fields.maturityDate : '',
        liquidity: info.liquidity ? fields.liquidity : 'unknown',
        quantityMicro
    };
}

// The two ways of noting one: with what was put in and when, or only with what it is worth today.
export type InvestmentAddMode = 'amount' | 'value';

export interface InvestmentOpening {
    amountText: string;
    // "YYYY-MM-DD"
    date: string;
    // account id, or "0" for money that was already invested
    fromAccountId: string;
    valueText: string;
}

// An amount field: 0 when empty, null when it is not a valid amount.
export function parseInvestmentAmount(text: string): number | null {
    if (!text.trim()) {
        return 0;
    }

    const cents = parseAmountTextToCents(text);

    return cents !== null && cents >= 0 && cents <= TRANSACTION_MAX_AMOUNT ? cents : null;
}

// 0 means "now" (today or no date). A past day is sent just after local noon (ADR-0035), so a
// transfer never falls before an opening balance of that day; an opening itself is sent at noon.
export function investmentUnixTime(date: string, today: string, opening: boolean = false): number {
    if (!date || date >= today) {
        return 0;
    }

    const ms = new Date(`${date}T12:00:0${opening ? 0 : 1}`).getTime();

    return Number.isNaN(ms) || ms < 0 ? 0 : Math.floor(ms / 1000);
}

// Null while something is missing or wrong.
export function toInvestmentCreateRequest(mode: InvestmentAddMode, fields: InvestmentFields, opening: InvestmentOpening, currency: string, today: string): InvestmentCreateRequest | null {
    const details = toInvestmentDetails(fields);
    const amount = mode === 'amount' ? parseInvestmentAmount(opening.amountText) : 0;
    const currentValue = parseInvestmentAmount(opening.valueText);

    if (!details || !fields.name.trim() || amount === null || currentValue === null) {
        return null;
    }

    if ((mode === 'amount' ? amount : currentValue) <= 0 || (mode === 'amount' && (opening.date > today || !opening.fromAccountId))) {
        return null;
    }

    return {
        ...details,
        name: fields.name.trim(),
        currency,
        amount,
        unixTime: mode === 'amount' ? investmentUnixTime(opening.date, today, opening.fromAccountId === '0') : 0,
        fromAccountId: mode === 'amount' ? opening.fromAccountId : '0',
        currentValue
    };
}
