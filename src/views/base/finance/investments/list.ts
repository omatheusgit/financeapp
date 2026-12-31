// The holdings and their totals, shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import type { InvestmentResponse, InvestmentType } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import { INVESTMENT_TYPES, averagePrice, formatQuantityMicro, getInvestmentType, isWithdrawable, largestHoldings, summarizeInvestments } from '@/lib/finance/investments.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';
import { todayDate } from '@/lib/finance/save.ts';

export function useInvestmentList(ui: SaveUi) {
    const { tt, formatCents, formatDateString, handleError } = ui;
    const accountsStore = useAccountsStore();

    const loading = ref<boolean>(true);
    const loaded = ref<boolean>(false);
    const holdings = ref<InvestmentResponse[]>([]);
    const filter = ref<InvestmentType | ''>('');

    const summary = computed(() => summarizeInvestments(holdings.value, ui.defaultCurrency.value, todayDate()));
    const largest = computed(() => largestHoldings(holdings.value, 3, ui.defaultCurrency.value));
    const types = computed(() => INVESTMENT_TYPES.filter(info => holdings.value.some(holding => holding.type === info.type)));
    // a filter whose last holding is gone shows everything again
    const activeFilter = computed<InvestmentType | ''>(() => types.value.some(info => info.type === filter.value) ? filter.value : '');
    const shown = computed(() => activeFilter.value ? holdings.value.filter(holding => holding.type === activeFilter.value) : holdings.value);

    function isAvailable(holding: InvestmentResponse): boolean {
        return isWithdrawable(holding, todayDate());
    }

    function describeRate(holding: InvestmentResponse): string {
        const rate = basisPointsToPercent(holding.rateBp);

        if (holding.indexer === 'none') {
            return '';
        }

        return tt(holding.rateBp ? `investments.rate.${holding.indexer}` : `investments.indexer.${holding.indexer}`, { rate });
    }

    function describe(holding: InvestmentResponse): string {
        return [
            tt(getInvestmentType(holding.type).name),
            holding.institution,
            describeRate(holding),
            holding.maturityDate ? tt('investments.matures', { date: formatDateString(holding.maturityDate) }) : ''
        ].filter(part => !!part).join(' · ');
    }

    // a gain carries its "+"; a loss carries the "-" of the amount and is never called spending
    function formatResult(result: number, currency: string): string {
        return (result > 0 ? '+' : '') + formatCents(result, currency);
    }

    // "10 quotas · average price R$ 9,80"; empty without quotas
    function describeQuantity(holding: InvestmentResponse): string {
        if (!holding.quantityMicro) {
            return '';
        }

        const price = averagePrice(holding.invested, holding.quantityMicro);

        return tt('investments.quantityOf', { quantity: formatQuantityMicro(holding.quantityMicro), price: price === null ? '-' : formatCents(price, holding.currency) });
    }

    function reload(): Promise<void> {
        loading.value = true;

        return Promise.all([
            services.getAllInvestments().then(response => {
                holdings.value = response.data?.result ?? [];
                loaded.value = true;
            }),
            // the forms need the accounts; "nothing changed" is not a failure
            accountsStore.loadAllAccounts({ force: false }).catch(error => {
                if (!error?.isUpToDate) {
                    throw error;
                }
            })
        ]).then(() => {}).catch(error => {
            handleError(error, 'Unable to retrieve the investments');
        }).finally(() => {
            loading.value = false;
        });
    }

    return { loading, loaded, holdings, filter, summary, largest, types, activeFilter, shown, isAvailable, describe, describeQuantity, formatResult, reload };
}
