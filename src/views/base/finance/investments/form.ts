// Noting an investment and editing it, shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { InvestmentResponse, InvestmentType } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import {
    INVESTMENT_TYPES,
    type InvestmentAddMode,
    type InvestmentFields,
    type InvestmentOpening,
    averagePrice,
    emptyInvestmentFields,
    fieldsOfHolding,
    getInvestmentType,
    isWithdrawable,
    parseInvestmentAmount,
    parseQuantityMicro,
    toInvestmentCreateRequest,
    toInvestmentDetails,
    typedQuotaTotal
} from '@/lib/finance/investments.ts';
import { centsToText, todayDate } from '@/lib/finance/save.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { useInvestmentAccounts } from './accounts.ts';
import { useInvestmentRefresh } from './refresh.ts';

export type InvestmentFormStep = 'how' | 'type' | 'fields';

export function useInvestmentForm(ui: SaveUi, emit: (name: 'changed') => void) {
    const { showToast, handleError, defaultCurrency } = ui;
    const refresh = useInvestmentRefresh();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const step = ref<InvestmentFormStep>('how');
    const mode = ref<InvestmentAddMode>('amount');
    const editing = ref<InvestmentResponse | null>(null);
    const fields = ref<InvestmentFields>(emptyInvestmentFields());
    const opening = ref<InvestmentOpening>({ amountText: '', date: '', fromAccountId: '0', valueText: '' });
    // optional price of one quota: with the quantity it fills the amount (or the value of today)
    const priceText = ref<string>('');
    let requestKey = '';

    const currency = computed<string>(() => editing.value?.currency ?? defaultCurrency.value);
    const { accountOptions, defaultAccountId } = useInvestmentAccounts(() => currency.value, () => editing.value?.accountId ?? '');

    const typeInfo = computed(() => getInvestmentType(fields.value.type));
    const amount = computed(() => parseInvestmentAmount(opening.value.amountText));
    const value = computed(() => parseInvestmentAmount(opening.value.valueText));
    const amountError = computed<boolean>(() => amount.value === null);
    const valueError = computed<boolean>(() => value.value === null);
    const quantityError = computed<boolean>(() => typeInfo.value.quantity && parseQuantityMicro(fields.value.quantity) === null);
    const rateError = computed<boolean>(() => !!typeInfo.value.indexers.length && !toInvestmentDetails({ ...fields.value, quantity: '' }));
    const priceError = computed<boolean>(() => parseInvestmentAmount(priceText.value) === null);
    const source = computed(() => accountOptions.value.find(account => account.id === opening.value.fromAccountId));
    const notEnough = computed<boolean>(() => !editing.value && mode.value === 'amount' && !!source.value
        && (amount.value ?? 0) > Number(source.value.balance));

    const request = computed(() => toInvestmentCreateRequest(mode.value, fields.value, opening.value, currency.value, todayDate()));
    const canSubmit = computed<boolean>(() => editing.value
        ? !!fields.value.name.trim() && !!toInvestmentDetails(fields.value)
        : !!request.value && !notEnough.value && !priceError.value);

    // What the app works out from what was typed.
    const available = computed<boolean>(() => {
        const details = toInvestmentDetails({ ...fields.value, quantity: '', rate: '' });
        return !!details && isWithdrawable(details, todayDate());
    });
    // null while there is nothing to compare
    const result = computed<number | null>(() => mode.value === 'amount' && (amount.value ?? 0) > 0 && (value.value ?? 0) > 0
        ? (value.value as number) - (amount.value as number) : null);
    const quotaPrice = computed<number | null>(() => typeInfo.value.quantity
        ? averagePrice(editing.value ? editing.value.invested : amount.value ?? 0, parseQuantityMicro(fields.value.quantity) ?? 0) : null);

    const title = computed<string>(() => {
        if (editing.value) {
            return ui.tt('investments.editTitle');
        }

        return ui.tt(step.value === 'how' ? 'investments.how' : step.value === 'type' ? 'investments.what' : 'investments.add');
    });
    const sources = computed(() => [
        ...accountOptions.value.map(account => ({ id: account.id, name: account.name })),
        { id: '0', name: ui.tt('investments.alreadyInvested') }
    ]);
    const typeOptions = computed(() => INVESTMENT_TYPES.map(info => ({ value: info.type, title: ui.tt(info.name) })));
    const indexerOptions = computed(() => ['none' as const, ...typeInfo.value.indexers].map(value => ({ value, title: ui.tt(`investments.indexer.${value}`) })));
    const liquidityOptions = computed(() => (['daily', 'at_maturity', 'unknown'] as const).map(value => ({ value, title: ui.tt(`investments.liquidity.${value}`) })));

    function open(holding?: InvestmentResponse): void {
        editing.value = holding ?? null;
        step.value = holding ? 'fields' : 'how';
        mode.value = 'amount';
        fields.value = holding ? fieldsOfHolding(holding) : emptyInvestmentFields();
        opening.value = { amountText: '', date: todayDate(), fromAccountId: '0', valueText: '' };
        opening.value.fromAccountId = defaultAccountId();
        priceText.value = '';
        requestKey = generateRandomUUID();
        submitting.value = false;
        opened.value = true;
    }

    function chooseMode(chosen: InvestmentAddMode): void {
        mode.value = chosen;
        step.value = 'type';
    }

    function chooseType(type: InvestmentType): void {
        priceText.value = '';
        fields.value = { ...emptyInvestmentFields(type), name: fields.value.name, institution: fields.value.institution };
        step.value = 'fields';
    }

    // Editing keeps the typed values; only what the new type does not ask is dropped on save.
    function changeType(type: InvestmentType): void {
        const indexers = getInvestmentType(type).indexers;

        fields.value = { ...fields.value, type, indexer: indexers.includes(fields.value.indexer) ? fields.value.indexer : indexers[0] ?? 'none' };
    }

    function fillFromPrice(): void {
        const total = typedQuotaTotal(fields.value.quantity, priceText.value);

        if (total !== null) {
            opening.value[mode.value === 'amount' ? 'amountText' : 'valueText'] = centsToText(total);
        }
    }

    function setQuantity(text: string): void {
        fields.value.quantity = text;

        if (!editing.value) {
            fillFromPrice();
        }
    }

    function setPrice(text: string): void {
        priceText.value = text;
        fillFromPrice();
    }

    // A total typed by hand replaces the price, so a later change of quantity keeps it.
    function setTotal(text: string): void {
        opening.value[mode.value === 'amount' ? 'amountText' : 'valueText'] = text;
        priceText.value = '';
    }

    function back(): void {
        step.value = step.value === 'fields' ? 'type' : 'how';
    }

    function submit(): void {
        if (!canSubmit.value || submitting.value) {
            return;
        }

        const holding = editing.value;
        let sent;

        if (holding) {
            const details = toInvestmentDetails(fields.value);

            if (!details) {
                return;
            }

            sent = services.modifyInvestment({ ...details, accountId: holding.accountId, name: fields.value.name.trim() });
        } else {
            sent = services.createInvestment(request.value!, requestKey);
        }

        submitting.value = true;

        sent.then(() => {
            opened.value = false;
            showToast('investments.saved');
            refresh();
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to save the investment');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return {
        title, sources, typeOptions, indexerOptions, liquidityOptions,
        opened, submitting, step, mode, editing, fields, opening, currency, accountOptions, typeInfo, source,
        amount, value, amountError, valueError, quantityError, rateError, notEnough, canSubmit, available, result, quotaPrice,
        priceText, priceError,
        open, chooseMode, chooseType, changeType, setQuantity, setPrice, setTotal, back, submit
    };
}
