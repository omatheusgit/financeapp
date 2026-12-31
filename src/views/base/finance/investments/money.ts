// Deposit, redemption and "value at the bank today", shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { InvestmentResponse } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import { investmentUnixTime, parseInvestmentAmount } from '@/lib/finance/investments.ts';
import { centsToText, todayDate } from '@/lib/finance/save.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { useInvestmentAccounts } from './accounts.ts';
import { useInvestmentRefresh } from './refresh.ts';

export type InvestmentMoneyKind = 'deposit' | 'redeem' | 'value';

export function useInvestmentMoney(ui: SaveUi, emit: (name: 'changed') => void) {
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
    let requestKey = '';

    const currency = computed<string>(() => holding.value?.currency ?? ui.defaultCurrency.value);
    const { accountOptions, defaultAccountId } = useInvestmentAccounts(() => currency.value, () => holding.value?.accountId ?? '');

    const amount = computed(() => parseInvestmentAmount(amountText.value));
    const amountError = computed<boolean>(() => amount.value === null);
    const source = computed(() => accountOptions.value.find(account => account.id === otherAccountId.value));
    const notEnough = computed<boolean>(() => kind.value === 'deposit' && !!source.value && (amount.value ?? 0) > Number(source.value.balance));
    const tooMuch = computed<boolean>(() => kind.value === 'redeem' && !!holding.value && (amount.value ?? 0) > holding.value.value);
    // yield (positive) or loss of the typed value
    const difference = computed<number | null>(() => kind.value === 'value' && holding.value && amountText.value.trim() && amount.value !== null
        ? amount.value - holding.value.value : null);

    const canSubmit = computed<boolean>(() => {
        if (!holding.value || amount.value === null || !amountText.value.trim()) {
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
        otherAccountId.value = defaultAccountId();
        requestKey = generateRandomUUID();
        submitting.value = false;
        opened.value = true;
    }

    function send(target: InvestmentResponse, cents: number) {
        const accountId = target.accountId;
        const unixTime = investmentUnixTime(date.value, todayDate());

        switch (kind.value) {
            case 'deposit':
                return services.depositInvestment({ accountId, fromAccountId: otherAccountId.value, amount: cents, unixTime }, requestKey);
            case 'redeem':
                return services.redeemInvestment({ accountId, toAccountId: otherAccountId.value, amount: cents, unixTime }, requestKey);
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
        open, submit
    };
}
