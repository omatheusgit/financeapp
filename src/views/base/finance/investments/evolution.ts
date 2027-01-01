// The 12-month evolution (evolution.json, ADR-0047), shared by the computer and the phone.
// It only reads what the server computed: no projection, ranking or advice.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { EvolutionAccount, EvolutionPoint, EvolutionResponse } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';

// why a month has no numbers: before the first record, or an old quota trade without its value
export type EvolutionGap = '' | 'before' | 'value';

export interface EvolutionMonth {
    // "YYYY-MM"
    readonly month: string;
    readonly value: number | null;
    readonly invested: number | null;
    readonly gap: EvolutionGap;
}

export interface EvolutionGapRange {
    readonly from: string;
    readonly to: string;
    readonly gap: Exclude<EvolutionGap, ''>;
}

export interface EvolutionMeasure {
    // null when it cannot be compared, and then "reason" says why
    readonly amount: number | null;
    // the owner's money minus this amount
    readonly difference: number | null;
    readonly reason: '' | 'missing' | 'tooSoon';
}

export interface EvolutionToday {
    readonly value: number | null;
    readonly cdi: EvolutionMeasure;
    readonly ipca: EvolutionMeasure;
    // the IPCA of the month that just ended is not published yet
    readonly ipcaPartial: boolean;
}

// The first day with money among the counted accounts, "" when none had any.
export function firstSince(accounts: readonly EvolutionAccount[]): string {
    return accounts.map(account => account.since).filter(since => !!since).sort()[0] ?? '';
}

// A month before the first record is a gap, never a zero.
export function toEvolutionMonths(points: readonly EvolutionPoint[], since: string): EvolutionMonth[] {
    return points.map(point => {
        const month = point.date.substring(0, 7);

        if (!since || point.date < since) {
            return { month, value: null, invested: null, gap: 'before' };
        }

        return { month, value: point.value, invested: point.invested, gap: point.value === null ? 'value' : '' };
    });
}

// Months in a row with the same reason are told once.
export function evolutionGapRanges(months: readonly EvolutionMonth[]): EvolutionGapRange[] {
    const ranges: EvolutionGapRange[] = [];
    let previous: EvolutionGap = '';

    for (const { month, gap } of months) {
        if (gap) {
            const last = ranges[ranges.length - 1];

            if (last && previous === gap) {
                ranges[ranges.length - 1] = { ...last, to: month };
            } else {
                ranges.push({ from: month, to: month, gap });
            }
        }

        previous = gap;
    }

    return ranges;
}

function monthNumber(date: string): number {
    return Number(date.substring(0, 4)) * 12 + Number(date.substring(5, 7));
}

function measure(value: number | null, amount: number | null, tooSoon: boolean): EvolutionMeasure {
    if (tooSoon) {
        return { amount: null, difference: null, reason: 'tooSoon' };
    }

    return { amount, difference: value === null || amount === null ? null : value - amount, reason: amount === null ? 'missing' : '' };
}

// Today's money next to the CDI and the IPCA; null without money to compare.
export function compareEvolutionToday(points: readonly EvolutionPoint[], since: string): EvolutionToday | null {
    const today = points[points.length - 1];

    if (!today || !since || (today.value === 0 && today.invested === 0)) {
        return null;
    }

    // The IPCA corrects whole months after the one the money came in and before the current one:
    // until there is one, it would only repeat what was put in.
    const noWholeMonth = monthNumber(today.date) - monthNumber(since) < 2;

    return {
        value: today.value,
        cdi: measure(today.value, today.cdiValue, false),
        ipca: measure(today.value, today.ipcaValue, noWholeMonth),
        ipcaPartial: !noWholeMonth && today.ipcaPartial
    };
}

// The key of the one sentence that sums the comparison up, "" when there is nothing to say.
export function evolutionSentenceKey(today: EvolutionToday): string {
    const ipca = today.ipca.difference;
    const cdi = today.cdi.difference;

    if (ipca !== null) {
        if (ipca < 0) {
            return 'investments.evolution.sentence.belowIpca';
        } else if (ipca === 0) {
            return 'investments.evolution.sentence.sameIpca';
        } else if (cdi === null) {
            return 'investments.evolution.sentence.aboveIpca';
        }

        return cdi < 0 ? 'investments.evolution.sentence.aboveIpcaBelowCdi' : 'investments.evolution.sentence.aboveBoth';
    }

    if (cdi === null) {
        return '';
    }

    return cdi < 0 ? 'investments.evolution.sentence.belowCdi' : cdi > 0 ? 'investments.evolution.sentence.aboveCdi' : 'investments.evolution.sentence.sameCdi';
}

export interface EvolutionBar {
    readonly month: string;
    // percent of the highest amount of the period; null leaves the month empty
    readonly value: number | null;
    readonly invested: number | null;
    // whether the axis names this month: every third one, counting back from today
    readonly labelled: boolean;
}

// The bars of a chart drawn without a chart library, as on the phone.
export function toEvolutionBars(months: readonly EvolutionMonth[]): { highest: number, bars: EvolutionBar[] } {
    const highest = Math.max(0, ...months.flatMap(month => [month.value ?? 0, month.invested ?? 0]));
    const height = (cents: number | null): number | null => cents === null ? null : highest ? Math.max(0, cents) * 100 / highest : 0;

    return {
        highest,
        bars: months.map((month, index) => ({
            month: month.month,
            value: height(month.value),
            invested: height(month.invested),
            labelled: (months.length - 1 - index) % 3 === 0
        }))
    };
}

// "MM/YY" for the axis, the same in both languages
export function formatEvolutionMonth(month: string): string {
    return `${month.substring(5, 7)}/${month.substring(2, 4)}`;
}

export function useEvolution(ui: SaveUi) {
    const { tt, formatCents, formatDateString, handleError } = ui;

    const loading = ref<boolean>(true);
    const evolution = ref<EvolutionResponse | null>(null);

    const accounts = computed(() => evolution.value?.accounts ?? []);
    const skippedCurrencies = computed(() => evolution.value?.skippedCurrencies ?? []);
    // nothing to tell about: no counted account and none left out for its currency
    const visible = computed(() => accounts.value.length > 0 || skippedCurrencies.value.length > 0);
    const since = computed(() => firstSince(accounts.value));
    const months = computed(() => toEvolutionMonths(evolution.value?.points ?? [], since.value));
    const monthsWithNumbers = computed(() => months.value.filter(month => month.invested !== null).length);
    const today = computed(() => compareEvolutionToday(evolution.value?.points ?? [], since.value));
    const format = (cents: number): string => formatCents(cents, evolution.value?.currency);

    const gapTexts = computed(() => evolutionGapRanges(months.value).map(range => tt(
        range.from === range.to ? 'investments.evolution.gapOne' : 'investments.evolution.gapRange',
        { from: formatEvolutionMonth(range.from), to: formatEvolutionMonth(range.to), reason: tt(`investments.evolution.gap.${range.gap}`) })));

    const accountTexts = computed(() => accounts.value.map(account => {
        const kind = tt(`investments.evolution.kind.${account.kind}`);

        if (!account.since) {
            return tt('investments.evolution.accountEmpty', { name: account.name, kind });
        }

        return tt(account.investedKnown ? 'investments.evolution.account' : 'investments.evolution.accountValueOnly',
            { name: account.name, kind, date: formatDateString(account.since) });
    }));

    const rows = computed(() => {
        const result = today.value;

        if (!result) {
            return [];
        }

        return (['cdi', 'ipca'] as const).map(key => {
            const { amount, difference, reason } = result[key];
            let detail = '';

            if (reason) {
                detail = tt(`investments.evolution.reason.${key}.${reason}`);
            } else if (difference !== null) {
                detail = difference === 0 ? tt('investments.evolution.same')
                    : tt(difference > 0 ? 'investments.evolution.more' : 'investments.evolution.less', { amount: format(Math.abs(difference)) });
            }

            return { key, name: tt(`investments.evolution.${key}`), amount: amount === null ? '-' : format(amount), detail };
        });
    });

    const moneyToday = computed(() => today.value && today.value.value !== null ? format(today.value.value) : '-');

    const sentence = computed(() => {
        const key = today.value ? evolutionSentenceKey(today.value) : '';
        return key ? tt(key) : '';
    });

    const ratesThrough = computed(() => {
        const cdi = evolution.value?.cdiThrough ?? '';
        const ipca = evolution.value?.ipcaThrough ?? '';

        return [
            cdi ? tt('investments.evolution.cdiThrough', { date: formatDateString(cdi) }) : '',
            ipca ? tt('investments.evolution.ipcaThrough', { month: `${ipca.substring(5, 7)}/${ipca.substring(0, 4)}` }) : ''
        ].filter(text => !!text).join(' · ');
    });

    function reload(): Promise<void> {
        loading.value = true;

        return services.getInvestmentEvolution().then(response => {
            evolution.value = response.data?.result ?? null;
        }).catch(error => {
            handleError(error, 'Unable to retrieve the evolution of the investments');
        }).finally(() => {
            loading.value = false;
        });
    }

    return {
        loading, visible, months, monthsWithNumbers, today, moneyToday, rows, sentence,
        gapTexts, accountTexts, skippedCurrencies, ratesThrough, format, reload
    };
}
