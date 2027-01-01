// Dividends ("Proventos", ADR-0048 and 0049), shared by the computer and the phone: the list with its
// totals, the form (new, edit expected, mark as received) and the delete confirmation.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type {
    InvestmentDividend,
    InvestmentDividendsResponse,
    InvestmentResponse
} from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import { parseInvestmentAmount } from '@/lib/finance/investments.ts';
import {
    type DividendFields,
    canSaveDividend,
    dividendDeleteKey,
    dividendErrorKey,
    dividendFieldError,
    dividendNoteKey,
    toDividendAgenda,
    toDividendBars
} from '@/lib/finance/dividends.ts';
import { centsToText, todayDate } from '@/lib/finance/save.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { useInvestmentAccounts } from './accounts.ts';
import { useInvestmentRefresh } from './refresh.ts';

export function useDividends(ui: SaveUi) {
    const { tt, formatCents, formatDateString, handleError, getAccountName } = ui;

    const loading = ref<boolean>(true);
    const data = ref<InvestmentDividendsResponse | null>(null);

    const dividends = computed(() => data.value?.dividends ?? []);
    const agenda = computed(() => toDividendAgenda(dividends.value));
    const chart = computed(() => toDividendBars(data.value?.months ?? []));
    const skippedCurrencies = computed(() => data.value?.skippedCurrencies ?? []);
    const format = (cents: number, currency?: string): string => formatCents(cents, currency ?? data.value?.currency);

    function holdingName(dividend: InvestmentDividend): string {
        return dividend.holdingDeleted ? tt('investments.dividends.deletedHolding', { name: dividend.holdingName }) : dividend.holdingName;
    }

    // "10/01/2027 · Conta do banco", and "the day has passed" for an expected one that is overdue
    function describe(dividend: InvestmentDividend): string {
        const expected = dividend.status === 'expected';

        return [
            formatDateString(dividend.date),
            dividend.toAccountId === '0' ? tt('investments.toOutside') : getAccountName(dividend.toAccountId),
            expected && dividend.date < todayDate() ? tt('investments.dividends.overdue') : ''
        ].filter(part => !!part).join(' · ');
    }

    function reload(): Promise<void> {
        loading.value = true;

        return services.getInvestmentDividends().then(response => {
            data.value = response.data?.result ?? null;
        }).catch(error => {
            handleError(error, 'Unable to retrieve the dividends');
        }).finally(() => {
            loading.value = false;
        });
    }

    return { loading, data, dividends, agenda, chart, skippedCurrencies, format, holdingName, describe, reload };
}

export type DividendFormKind = 'new' | 'edit' | 'receive';

export function useDividendForm(ui: SaveUi, holdings: () => readonly InvestmentResponse[], emit: (name: 'changed') => void) {
    const { tt, showToast, handleError, getAccountName } = ui;
    const refresh = useInvestmentRefresh();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const kind = ref<DividendFormKind>('new');
    const editing = ref<InvestmentDividend | null>(null);
    // opened from a holding: it cannot be changed
    const fixedHolding = ref<boolean>(false);
    const fields = ref<DividendFields>({ accountId: '', amountText: '', date: '', toAccountId: '0', status: 'received' });
    // why the server refused, shown in the form until something changes
    const refusal = ref<string>('');
    let requestKey = '';

    const holding = computed(() => holdings().find(item => item.accountId === fields.value.accountId));
    const currency = computed<string>(() => editing.value?.currency ?? holding.value?.currency ?? ui.defaultCurrency.value);
    const { accountOptions, defaultAccountId } = useInvestmentAccounts(() => currency.value, () => fields.value.accountId);

    // money of a dividend never goes into another investment
    const destinations = computed(() => [
        ...accountOptions.value.filter(account => !holdings().some(item => item.accountId === account.id))
            .map(account => ({ id: account.id, name: account.name })),
        { id: '0', name: tt('investments.toOutside') }
    ]);
    const holdingOptions = computed(() => holdings().map(item => ({ id: item.accountId, name: item.name })));
    const holdingText = computed<string>(() => editing.value?.holdingName ?? holding.value?.name ?? '');
    const title = computed<string>(() => tt({ new: 'investments.dividends.add', edit: 'investments.dividends.editTitle', receive: 'investments.dividends.receiveTitle' }[kind.value]));
    const errorText = computed<string>(() => {
        const key = dividendFieldError(fields.value, todayDate()) || refusal.value;

        return key ? tt(key, { name: getAccountName(fields.value.toAccountId) }) : '';
    });
    const note = computed<string>(() => tt(dividendNoteKey(fields.value.status, fields.value.toAccountId),
        { name: getAccountName(fields.value.toAccountId) }));
    const canSubmit = computed<boolean>(() => canSaveDividend(fields.value, todayDate()));

    function set<K extends keyof DividendFields>(name: K, value: DividendFields[K]): void {
        fields.value = { ...fields.value, [name]: value };
        refusal.value = '';

        // another holding may be in another currency, where the chosen destination does not exist
        if (name === 'accountId' && !destinations.value.some(account => account.id === fields.value.toAccountId)) {
            fields.value.toAccountId = defaultAccountId();
        }
    }

    function show(chosen: DividendFormKind, dividend: InvestmentDividend | null, values: DividendFields): void {
        kind.value = chosen;
        editing.value = dividend;
        fields.value = values;
        refusal.value = '';
        requestKey = generateRandomUUID();
        submitting.value = false;
        opened.value = true;
    }

    function open(target?: InvestmentResponse): void {
        const first = target ?? (holdings().length === 1 ? holdings()[0] : undefined);
        fixedHolding.value = !!target;
        show('new', null, { accountId: first?.accountId ?? '', amountText: '', date: todayDate(), toAccountId: '0', status: 'received' });
        fields.value.toAccountId = defaultAccountId();
    }

    function openExpected(chosen: 'edit' | 'receive', dividend: InvestmentDividend): void {
        const today = todayDate();
        fixedHolding.value = true;
        show(chosen, dividend, {
            accountId: dividend.accountId,
            amountText: centsToText(dividend.amount),
            date: chosen === 'receive' && dividend.date > today ? today : dividend.date,
            toAccountId: dividend.toAccountId,
            status: chosen === 'receive' ? 'received' : 'expected'
        });
    }

    function send(amount: number) {
        const { accountId, date, toAccountId, status } = fields.value;

        switch (kind.value) {
            case 'edit':
                return services.modifyInvestmentDividend({ id: editing.value!.id, amount, date, toAccountId });
            case 'receive':
                return services.receiveInvestmentDividend({ id: editing.value!.id, amount, date, toAccountId }, requestKey);
            default:
                return services.createInvestmentDividend({ accountId, amount, date, toAccountId, status }, requestKey);
        }
    }

    function submit(): void {
        if (!canSubmit.value || submitting.value) {
            return;
        }

        submitting.value = true;

        send(parseInvestmentAmount(fields.value.amountText)!).then(() => {
            opened.value = false;
            showToast('investments.dividends.saved');
            refresh();
            emit('changed');
        }).catch(error => {
            refusal.value = dividendErrorKey(error?.response?.data?.errorMessage);

            if (!refusal.value) {
                handleError(error, 'Unable to save the dividend');
            }
        }).finally(() => {
            submitting.value = false;
        });
    }

    return {
        opened, submitting, kind, fixedHolding, fields, currency, title, holdingText, holdingOptions, destinations,
        errorText, note, canSubmit, set, open, openExpected, submit
    };
}

export function useDividendRemove(ui: SaveUi, emit: (name: 'changed') => void) {
    const { tt, showToast, handleError, formatCents, formatDateString, getAccountName } = ui;
    const refresh = useInvestmentRefresh();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const dividend = ref<InvestmentDividend | null>(null);

    const question = computed<string>(() => {
        const target = dividend.value;

        return target ? tt('investments.dividends.deleteQuestion', {
            name: target.holdingName, amount: formatCents(target.amount, target.currency), date: formatDateString(target.date)
        }) : '';
    });
    // what happens to the money
    const consequence = computed<string>(() => {
        const target = dividend.value;

        return target ? tt(dividendDeleteKey(target), {
            account: getAccountName(target.toAccountId), amount: formatCents(target.amount, target.currency)
        }) : '';
    });

    function open(target: InvestmentDividend): void {
        dividend.value = target;
        submitting.value = false;
        opened.value = true;
    }

    function submit(): void {
        const target = dividend.value;

        if (!target || submitting.value) {
            return;
        }

        submitting.value = true;

        services.deleteInvestmentDividend({ id: target.id }).then(() => {
            opened.value = false;
            showToast('investments.dividends.deleted');
            refresh();
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to delete the dividend');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, dividend, question, consequence, open, submit };
}
