// Deposit, redemption and "value at the bank today", shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { InvestmentResponse } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import {
    formatQuantityMicro,
    getInvestmentType,
    investmentUnixTime,
    parseInvestmentAmount,
    parseQuantityMicro,
    typedQuotaTotal
} from '@/lib/finance/investments.ts';
import { centsToText, todayDate } from '@/lib/finance/save.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { useInvestmentAccounts } from './accounts.ts';
import { useInvestmentRefresh } from './refresh.ts';

export type InvestmentMoneyKind = 'deposit' | 'redeem' | 'value';

// quotas: the screen has the quantity and price fields of FII and ETF (the computer, for now).
export function useInvestmentMoney(ui: SaveUi, emit: (name: 'changed') => void, options: { quotas?: boolean } = {}) {
    const { showToast, handleError } = ui;
    const refresh = useInvestmentRefresh();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const kind = ref<InvestmentMoneyKind>('deposit');
    const holding = ref<InvestmentResponse | null>(null);
    const amountText = ref<string>('');
    // account id, or "0" for outside the app
    const otherAccountId = ref<string>('0');
    const date = ref<string>('');
    // typed only for FII and ETF
    const quantityText = ref<string>('');
    const priceText = ref<string>('');
    const feesText = ref<string>('');
    let requestKey = '';

    const currency = computed<string>(() => holding.value?.currency ?? ui.defaultCurrency.value);
    const { accountOptions, defaultAccountId } = useInvestmentAccounts(() => currency.value, () => holding.value?.accountId ?? '');

    const hasQuotaFields = computed<boolean>(() => !!options.quotas && !!holding.value && getInvestmentType(holding.value.type).quantity);
    // the same rule as the server: with money in it and no quantity, a trade cannot tell how many
    // quotas are left
    const unknownQuantity = computed<boolean>(() => hasQuotaFields.value
        && !holding.value!.quantityMicro && (holding.value!.value !== 0 || holding.value!.invested !== 0));
    // a buy or a sale typed as quantity and price
    const trade = computed<boolean>(() => hasQuotaFields.value && !unknownQuantity.value && kind.value !== 'value');
    // the value of today can be typed as the price of one quota
    const byPrice = computed<boolean>(() => hasQuotaFields.value && !!holding.value!.quantityMicro && kind.value === 'value');
    const heldText = computed<string>(() => formatQuantityMicro(holding.value?.quantityMicro ?? 0));

    const quantity = computed(() => parseQuantityMicro(quantityText.value));
    const price = computed(() => parseInvestmentAmount(priceText.value));
    // only a purchase adds fees
    const fees = computed(() => kind.value === 'deposit' ? parseInvestmentAmount(feesText.value) : 0);
    const tooManyQuotas = computed<boolean>(() => trade.value && kind.value === 'redeem' && (quantity.value ?? 0) > holding.value!.quantityMicro);
    const quantityErrorText = computed<string>(() => {
        if (quantity.value === null) {
            return ui.tt('investments.invalidQuantity');
        }

        return tooManyQuotas.value ? ui.tt('investments.tooManyQuotas', { quantity: heldText.value }) : '';
    });
    const priceErrorText = computed<string>(() => price.value === null ? ui.tt('Type a valid amount') : '');
    const feesErrorText = computed<string>(() => fees.value === null ? ui.tt('Type a valid amount') : '');
    // what is paid or received; null while something is missing
    const total = computed<number | null>(() => {
        const quotas = typedQuotaTotal(quantityText.value, priceText.value);

        return quotas === null || fees.value === null ? null : quotas + fees.value;
    });

    const amount = computed(() => trade.value ? total.value ?? 0 : parseInvestmentAmount(amountText.value));
    const amountError = computed<boolean>(() => amount.value === null);
    const source = computed(() => accountOptions.value.find(account => account.id === otherAccountId.value));
    const notEnough = computed<boolean>(() => kind.value === 'deposit' && !!source.value && (amount.value ?? 0) > Number(source.value.balance));
    // a sale of quotas is limited by the quantity: its price may be above the last one noted
    const tooMuch = computed<boolean>(() => !trade.value && kind.value === 'redeem' && !!holding.value && (amount.value ?? 0) > holding.value.value);
    // yield (positive) or loss of the typed value
    const difference = computed<number | null>(() => kind.value === 'value' && holding.value && amountText.value.trim() && amount.value !== null
        ? amount.value - holding.value.value : null);

    const canSubmit = computed<boolean>(() => {
        if (!holding.value || amount.value === null || (trade.value ? total.value === null : !amountText.value.trim())) {
            return false;
        }

        if (tooManyQuotas.value || (byPrice.value && price.value === null)) {
            return false;
        }

        // a holding can be worth nothing, but a deposit or redemption of nothing does not exist
        return kind.value === 'value' || (amount.value > 0 && !notEnough.value && !tooMuch.value && !!date.value && date.value <= todayDate());
    });

    const title = computed<string>(() => ui.tt(kind.value === 'value' ? 'investments.confirmValue' : `investments.${kind.value}`));
    const amountLabel = computed<string>(() => ui.tt({ deposit: 'investments.depositAmount', redeem: 'investments.redeemAmount', value: 'investments.bankValue' }[kind.value]));
    const others = computed(() => [
        ...accountOptions.value.map(account => ({ id: account.id, name: account.name })),
        { id: '0', name: ui.tt(kind.value === 'deposit' ? 'investments.alreadyInvested' : 'investments.toOutside') }
    ]);
    // empty while the typed amount can be used
    const errorText = computed<string>(() => {
        if (amountError.value) {
            return ui.tt('Type a valid amount');
        }

        if (notEnough.value) {
            return ui.tt('format.misc.savingsNotEnough', { name: source.value?.name ?? '' });
        }

        return tooMuch.value ? ui.tt('investments.tooMuch') : '';
    });

    function open(chosen: InvestmentMoneyKind, target: InvestmentResponse): void {
        kind.value = chosen;
        holding.value = target;
        amountText.value = chosen === 'value' ? centsToText(target.value) || '0,00' : '';
        date.value = todayDate();
        quantityText.value = '';
        priceText.value = '';
        feesText.value = '';
        otherAccountId.value = defaultAccountId();
        requestKey = generateRandomUUID();
        submitting.value = false;
        opened.value = true;
    }

    // The price of one quota today fills the value; without one, the value goes back to the noted one.
    function setPrice(text: string): void {
        priceText.value = text;

        if (byPrice.value) {
            const value = typedQuotaTotal(heldText.value, text) ?? holding.value!.value;
            amountText.value = centsToText(value) || '0,00';
        }
    }

    // A value typed by hand replaces the price.
    function setAmount(text: string): void {
        amountText.value = text;

        if (byPrice.value) {
            priceText.value = '';
        }
    }

    function send(target: InvestmentResponse, cents: number) {
        const accountId = target.accountId;
        const unixTime = investmentUnixTime(date.value, todayDate());
        const quotas = trade.value ? { quantityMicro: quantity.value! } : {};

        switch (kind.value) {
            case 'deposit':
                return services.depositInvestment({ accountId, fromAccountId: otherAccountId.value, amount: cents, unixTime, ...quotas }, requestKey);
            case 'redeem':
                return services.redeemInvestment({ accountId, toAccountId: otherAccountId.value, amount: cents, unixTime, ...quotas }, requestKey);
            default:
                return services.confirmInvestmentValue({ accountId, value: cents });
        }
    }

    function submit(): void {
        if (!canSubmit.value || submitting.value) {
            return;
        }

        submitting.value = true;

        send(holding.value!, amount.value!).then(() => {
            opened.value = false;
            showToast(`investments.done.${kind.value}`);
            refresh();
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to save the investment');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return {
        title, amountLabel, others, errorText,
        opened, submitting, kind, holding, amountText, otherAccountId, date, currency, accountOptions,
        amount, amountError, source, notEnough, tooMuch, difference, canSubmit,
        unknownQuantity, trade, byPrice, heldText, quantityText, priceText, feesText,
        quantityErrorText, priceErrorText, feesErrorText, total,
        open, setPrice, setAmount, submit
    };
}
