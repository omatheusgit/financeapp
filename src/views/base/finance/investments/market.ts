// Official rates and the CDB x LCI calculator, shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { ComparisonResponse, OfficialRateResponse } from '@/models/finance_market.ts';
import services from '@/lib/services.ts';
import {
    type CompareFields,
    compareVerdict,
    emptyCompareFields,
    formatMonth,
    formatRatePercent,
    parseCdiPercent,
    parseCompareAmount,
    parseCompareDays,
    rateNameKey,
    rateValueKey,
    toCompareRequest
} from '@/lib/finance/market.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';

export function useMarket(ui: SaveUi) {
    const { tt, formatCents, formatDateString, handleError } = ui;

    const loading = ref<boolean>(true);
    const loaded = ref<boolean>(false);
    const rates = ref<OfficialRateResponse[]>([]);
    const fields = ref<CompareFields>(emptyCompareFields());
    const comparing = ref<boolean>(false);
    const comparison = ref<ComparisonResponse | null>(null);

    const rateRows = computed(() => rates.value.map(rate => ({
        key: rate.key,
        name: tt(rateNameKey(rate.key)),
        value: tt(rateValueKey(rate.key), { rate: formatRatePercent(rate.valueE8) }),
        // the IPCA is of a month, the others of a day
        date: rate.key === 'ipca12m'
            ? tt('market.upToMonth', { month: formatMonth(rate.date) })
            : tt('market.asOf', { date: formatDateString(rate.date) })
    })));

    // only a typed value is marked wrong; an empty field just keeps the button off
    const errors = computed(() => ({
        amount: !!fields.value.amountText.trim() && parseCompareAmount(fields.value.amountText) === null,
        days: !!fields.value.daysText.trim() && parseCompareDays(fields.value.daysText) === null,
        cdb: !!fields.value.cdbText.trim() && parseCdiPercent(fields.value.cdbText) === null,
        lci: !!fields.value.lciText.trim() && parseCdiPercent(fields.value.lciText) === null
    }));
    const request = computed(() => toCompareRequest(fields.value));

    const offers = computed(() => {
        const result = comparison.value;

        if (!result) {
            return [];
        }

        return (['cdb', 'lci'] as const).map(kind => ({
            kind,
            name: tt(`market.offer.${kind}`),
            total: formatCents(result[kind].total),
            yield: formatCents(result[kind].yield),
            ir: result[kind].irRateBp
                ? tt('market.incomeTax', { rate: basisPointsToPercent(result[kind].irRateBp), amount: formatCents(result[kind].ir) })
                : tt('market.exempt'),
            iof: result[kind].iof > 0 ? tt('market.iof', { amount: formatCents(result[kind].iof) }) : ''
        }));
    });

    const verdict = computed<string>(() => {
        if (!comparison.value) {
            return '';
        }

        const { winner, difference } = compareVerdict(comparison.value);
        return tt(`market.verdict.${winner}`, { amount: formatCents(difference) });
    });

    const assumption = computed<string>(() => comparison.value
        ? tt('market.assumption', { rate: formatRatePercent(comparison.value.cdiYearE8), date: formatDateString(comparison.value.cdiDate) })
        : '');

    // a result never stays on screen next to numbers it was not made from
    function setField(name: keyof CompareFields, text: string): void {
        fields.value[name] = text;
        comparison.value = null;
    }

    function compare(): void {
        const asked = request.value;

        if (!asked || comparing.value) {
            return;
        }

        comparing.value = true;

        services.compareInvestments(asked).then(response => {
            // the numbers may have changed while the server answered
            if (JSON.stringify(asked) === JSON.stringify(request.value)) {
                comparison.value = response.data?.result ?? null;
            }
        }).catch(error => {
            handleError(error, 'Unable to compare the offers');
        }).finally(() => {
            comparing.value = false;
        });
    }

    function reload(): Promise<void> {
        loading.value = true;

        return services.getInvestmentMarket().then(response => {
            rates.value = response.data?.result?.rates ?? [];
            loaded.value = true;
        }).catch(error => {
            handleError(error, 'Unable to retrieve the official rates');
        }).finally(() => {
            loading.value = false;
        });
    }

    return { loading, loaded, rateRows, fields, errors, request, comparing, offers, verdict, assumption, setField, compare, reload };
}
