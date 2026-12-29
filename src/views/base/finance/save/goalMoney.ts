// Shared by the computer and the phone "Guardar" screens.
import { AccountCategory } from '@/core/account.ts';
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { KeywordMatchMode } from '@/core/text.ts';
import { TransactionType } from '@/core/transaction.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { TransactionInfoResponse } from '@/models/transaction.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { announceGoalSaved } from '@/lib/announce_saved.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { buildContributionRequest, completesGoal, canSubmitContribution } from '@/lib/finance/goals.ts';
import { useMissingMoney } from './missingMoney.ts';
import { getJarUse, ownsJar } from '@/lib/finance/save.ts';
import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, centsToText } from '@/lib/finance/save.ts';

export function useSaveGoalMoney(ui: SaveUi, props: { readonly goals: GoalResponse[], readonly boxes: SavingsBoxResponse[] }, emit: (name: 'changed') => void) {
    const { tt, showToast, defaultCurrency, formatCents, formatDate, handleError } = ui;
    const accountsStore = useAccountsStore();
    const { missing, hasMoney, reloadAccounts } = useMissingMoney();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const goal = ref<GoalResponse | null>(null);
    const withdraw = ref<boolean>(false);
    const amountText = ref<string>('');
    const placeId = ref<string>('');
    // '' until picked, 'there' when the money is already in the place, else the account it leaves
    const from = ref<string>('');
    const ownerText = ref<string>('');
    const jarFields = ref<JarFields>(emptyJarFields());
    const destination = ref<'account' | 'transaction'>('account');
    const transactionId = ref<string>('');
    const loadingTransactions = ref<boolean>(false);
    const recentTransactions = ref<TransactionInfoResponse[]>([]);
    let requestKey = '';

    const owned = computed<boolean>(() => !!goal.value && ownsJar(goal.value));
    const firstPlace = computed<boolean>(() => !!goal.value && goal.value.placeKind === 'pending' && !goal.value.progress?.noted);
    const title = computed<string>(() => {
        if (withdraw.value) {
            return tt('Withdraw from goal');
        }

        if (firstPlace.value) {
            return tt('save.firstDeposit');
        }

        return tt(owned.value ? 'save.addToJar' : 'save.noteAmount');
    });

    const sameCurrency = computed(() => accountsStore.allVisiblePlainAccounts
        .filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category) && account.currency === (goal.value?.currency || defaultCurrency.value)));
    const placeOptions = computed(() => firstPlace.value ? accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category)) : sameCurrency.value);
    const sourceAccounts = computed(() => sameCurrency.value.filter(account => account.id !== placeId.value));

    const jarUse = computed(() => getJarUse(props.goals, placeId.value, goal.value?.id ?? ''));
    const isJar = computed<boolean>(() => placeId.value === NEW_SAVINGS_ACCOUNT || props.boxes.some(box => box.accountId === placeId.value));
    const jarOwner = computed<GoalResponse | undefined>(() => isJar.value ? jarUse.value.owner : undefined);

    const amountCents = computed<number | null>(() => parseAmountTextToCents(amountText.value));
    const ownerCents = computed<number | null>(() => ownerText.value.trim() ? parseAmountTextToCents(ownerText.value) : null);
    const transactionOptions = computed(() => recentTransactions.value
        .filter(tx => tx.type !== TransactionType.ModifyBalance)
        .map(tx => ({
            id: tx.id,
            amount: Math.abs(tx.sourceAmount),
            title: `${formatDate(tx.time)} · ${tx.comment || getTransactionTypeName(tx.type)} · ${formatCents(tx.sourceAmount, accountsStore.allAccountsMap[tx.sourceAccountId]?.currency)}`
        })));
    const selectedTransactionAmount = computed<number>(() => transactionOptions.value.find(option => option.id === transactionId.value)?.amount ?? 0);

    const canSubmit = computed<boolean>(() => {
        const amount = amountCents.value ?? 0;

        if (!goal.value) {
            return false;
        }

        if (withdraw.value) {
            return canSubmitContribution({
                amount,
                accountId: destination.value === 'account' ? placeId.value : null,
                transactionId: destination.value === 'transaction' ? transactionId.value : null,
                maxAmount: TRANSACTION_MAX_AMOUNT,
                transactionMaxAmount: selectedTransactionAmount.value
            });
        }

        return canSubmitContribution({ amount, accountId: placeId.value, maxAmount: TRANSACTION_MAX_AMOUNT })
            && !!from.value
            && (!jarOwner.value || (ownerCents.value !== null && ownerCents.value >= 0))
            && (placeId.value !== NEW_SAVINGS_ACCOUNT || canSaveJarFields(jarFields.value));
    });

    function getTransactionTypeName(type: number): string {
        switch (type) {
            case TransactionType.Income:
                return tt('Income');
            case TransactionType.Expense:
                return tt('Expense');
            case TransactionType.Transfer:
                return tt('Transfer');
            default:
                return '';
        }
    }

    function open(target: GoalResponse, takeOut?: boolean): void {
        goal.value = target;
        withdraw.value = !!takeOut;
        amountText.value = '';
        placeId.value = target.accountId && target.accountId !== '0' ? target.accountId : '';
        from.value = ownsJar(target) ? '' : 'there';
        ownerText.value = '';
        jarFields.value = emptyJarFields();
        destination.value = 'account';
        transactionId.value = '';
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    function onPlaceChanged(value: string): void {
        placeId.value = value;

        if (from.value === value) {
            from.value = 'there';
        }
    }

    function onDestinationChanged(value: 'account' | 'transaction'): void {
        destination.value = value;
        transactionId.value = '';

        if (value === 'transaction' && recentTransactions.value.length < 1) {
            loadRecentTransactions();
        }
    }

    function onTransactionSelected(id: string): void {
        transactionId.value = id;

        if (id) {
            amountText.value = centsToText(selectedTransactionAmount.value);
        }
    }

    function loadRecentTransactions(): void {
        loadingTransactions.value = true;

        services.getTransactions({
            maxTime: 0,
            minTime: 0,
            count: 50,
            page: 1,
            withCount: false,
            type: 0,
            categoryIds: '',
            accountIds: '',
            tagFilter: '',
            amountFilter: '',
            keyword: '',
            matchMode: KeywordMatchMode.Default.type
        }).then(response => {
            recentTransactions.value = response.data?.result?.items ?? [];
        }).catch(error => {
            handleError(error, 'Unable to retrieve transaction list');
        }).finally(() => {
            loadingTransactions.value = false;
        });
    }

    // The box of a first deposit. Money already at the bank is its initial balance. The id is kept,
    // so saving again after a failure does not create a second box.
    async function createJar(target: GoalResponse, amount: number): Promise<void> {
        // The box records the account the deposit comes from; the deposit itself moves the money.
        const response = await services.saveSavingsBox({
            accountId: '0',
            name: target.name.slice(0, 64),
            currency: defaultCurrency.value,
            fromAccountId: from.value === 'there' ? '0' : from.value,
            amount: 0,
            ...toJarRequest(jarFields.value),
            goalId: '0',
            initialBalance: from.value === 'there' ? amount : 0
        }, requestKey);
        placeId.value = response.data.result.accountId;
        emit('changed');
    }

    async function submit(): Promise<void> {
        const target = goal.value;
        const amount = amountCents.value;

        if (!canSubmit.value || !target || amount === null) {
            return;
        }

        submitting.value = true;

        try {
            // checked before the box is created, so nothing is left behind
            if (!withdraw.value && from.value !== 'there' && !await hasMoney(from.value, amount)) {
                return;
            }

            const newJar = !withdraw.value && placeId.value === NEW_SAVINGS_ACCOUNT;
            // only the goal that is alone in a box, and had nothing anywhere else, takes all of it
            const takesJar = !withdraw.value && firstPlace.value && isJar.value && !jarUse.value.owner && !jarUse.value.shared;

            if (newJar) {
                await createJar(target, amount);
            }

            const fromAccount = !withdraw.value && from.value !== 'there' ? from.value : '';
            const request = buildContributionRequest({
                goalId: target.id,
                amount,
                withdraw: withdraw.value,
                accountId: !withdraw.value || destination.value === 'account' ? placeId.value : null,
                transactionId: withdraw.value && destination.value === 'transaction' ? transactionId.value : null
            });

            await services.addGoalContribution({
                ...request,
                fromAccountId: fromAccount || undefined,
                wholeJar: takesJar || undefined,
                jarOwnerAmount: !withdraw.value && jarOwner.value ? ownerCents.value ?? 0 : undefined
            }, fromAccount ? requestKey : undefined);

            opened.value = false;

            if (withdraw.value || !announceGoalSaved({ completed: completesGoal(target.progress, amount) })) {
                showToast('Money saved to goal');
            }

            emit('changed');
        } catch (error) {
            handleError(error, 'Unable to save money to goal');
        } finally {
            submitting.value = false;
        }
    }

    return {
        missing,
        reloadAccounts,
        opened,
        submitting,
        goal,
        withdraw,
        amountText,
        placeId,
        from,
        ownerText,
        jarFields,
        destination,
        transactionId,
        loadingTransactions,
        recentTransactions,
        owned,
        firstPlace,
        title,
        sameCurrency,
        placeOptions,
        sourceAccounts,
        jarUse,
        isJar,
        jarOwner,
        amountCents,
        ownerCents,
        transactionOptions,
        selectedTransactionAmount,
        canSubmit,
        getTransactionTypeName,
        open,
        onPlaceChanged,
        onDestinationChanged,
        onTransactionSelected,
        loadRecentTransactions,
        createJar,
        submit
    };
}
