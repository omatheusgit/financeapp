// Shared by the computer and the phone "Guardar" screens.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { NEW_SAVINGS_ACCOUNT } from '@/views/base/finance/savingsNewAccount.ts';
import { AccountCategory } from '@/core/account.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, todayDate } from '@/lib/finance/save.ts';
import { useMissingMoney } from './missingMoney.ts';

// Value of the source select for money that was already put aside and is in no account of the app.
export const MONEY_OUTSIDE_APP = 'outside';

function isKeepingCategory(category: number): boolean {
    return category === AccountCategory.SavingsAccount.type || category === AccountCategory.SavingsBox.type
        || category === AccountCategory.InvestmentAccount.type || category === AccountCategory.CertificateOfDeposit.type;
}

export function useSaveJarForm(ui: SaveUi, props: { readonly boxes: SavingsBoxResponse[] }, emit: (name: 'changed') => void) {
    const { showToast, showConfirm, defaultCurrency, handleError } = ui;
    const accountsStore = useAccountsStore();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const editing = ref<boolean>(false);
    const accountId = ref<string>('');
    const name = ref<string>('');
    const fields = ref<JarFields>(emptyJarFields());
    const goalId = ref<string>('0');
    // Where the money of a new box comes from: an account id, or MONEY_OUTSIDE_APP.
    const fromId = ref<string>('');
    const amountText = ref<string>('');
    const initialDate = ref<string>(todayDate());
    // Deleting a box with money and no account to go back to asks where it goes; '' leaves it.
    const removing = ref<boolean>(false);
    const moveToId = ref<string>('');
    let requestKey = '';

    const boxOf = computed<SavingsBoxResponse | undefined>(() => props.boxes.find(box => box.accountId === accountId.value));
    const boxBalance = computed<number>(() => boxOf.value?.balance ?? 0);
    const boxYield = computed<number>(() => boxOf.value?.pendingYield ?? 0);

    const moveOptions = computed(() => {
        const currency = accountsStore.allAccountsMap[accountId.value]?.currency;

        return accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category) && account.id !== accountId.value && account.currency === currency);
    });
    // The account the box came from, when the money can still go back to it.
    const parent = computed(() => moveOptions.value.find(account => account.id === boxOf.value?.parentAccountId));

    const freeAccounts = computed(() => {
        const used = new Set(props.boxes.map(box => box.accountId));

        return accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category) && !used.has(account.id));
    });
    // Accounts that already are money put aside can become the box themselves.
    const accountOptions = computed(() => editing.value ? accountsStore.allPlainAccounts
        : freeAccounts.value.filter(account => isKeepingCategory(account.category)));
    const sourceOptions = computed(() => freeAccounts.value.filter(account => account.currency === defaultCurrency.value));

    const { missing, hasMoney, reloadAccounts } = useMissingMoney();

    const creating = computed<boolean>(() => !editing.value && accountId.value === NEW_SAVINGS_ACCOUNT);
    const source = computed(() => fromId.value && fromId.value !== MONEY_OUTSIDE_APP ? accountsStore.allAccountsMap[fromId.value] : undefined);
    const amountParsed = computed<number | null>(() => amountText.value.trim() ? parseAmountTextToCents(amountText.value) : 0);
    const amountCents = computed<number>(() => amountParsed.value ?? 0);
    const sourceBalance = computed<number>(() => Number(source.value?.balance ?? 0));
    const notEnough = computed<boolean>(() => !!source.value && amountCents.value > 0 && amountCents.value > sourceBalance.value);
    const amountError = computed<boolean>(() => creating.value && amountParsed.value === null);

    const canSubmit = computed<boolean>(() => !!accountId.value
        && (!creating.value || (!!name.value.trim() && !amountError.value && !notEnough.value
            && amountCents.value <= TRANSACTION_MAX_AMOUNT && (!!fromId.value || amountCents.value === 0)))
        && canSaveJarFields(fields.value));

    function open(box?: SavingsBoxResponse): void {
        editing.value = !!box;
        accountId.value = box?.accountId ?? NEW_SAVINGS_ACCOUNT;
        name.value = '';
        goalId.value = box?.goalId || '0';
        amountText.value = '';
        fromId.value = sourceOptions.value.find(account => account.category === AccountCategory.CheckingAccount.type)?.id ?? '';
        requestKey = generateRandomUUID();
        initialDate.value = todayDate();
        removing.value = false;
        moveToId.value = '';
        fields.value = box ? {
            yieldKind: box.yieldKind,
            rate: box.yieldKind === 'none' ? '' : basisPointsToPercent(box.yieldRateBp),
            taxKind: box.taxKind,
            assetClass: box.assetClass || 'reserve',
            liquidityDays: box.liquidityDays,
            redeemRule: box.redeemRule || 'unknown',
            graceDays: box.graceDays,
            maturityDate: box.maturityDate
        } : emptyJarFields();
        opened.value = true;
    }

    // 0 means "now" (today or no date); a past day is sent as noon local time of that day.
    function initialUnixTime(): number {
        if (amountCents.value <= 0 || !initialDate.value || initialDate.value >= todayDate()) {
            return 0;
        }

        const ms = new Date(`${initialDate.value}T12:00:00`).getTime();
        return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000);
    }

    function getNewBoxRequest() {
        const outside = fromId.value === MONEY_OUTSIDE_APP;

        return {
            accountId: '0',
            name: name.value.trim(),
            currency: defaultCurrency.value,
            fromAccountId: outside || !fromId.value ? '0' : fromId.value,
            amount: outside ? 0 : amountCents.value,
            initialBalance: outside ? amountCents.value : 0,
            initialUnixTime: outside ? initialUnixTime() : 0
        };
    }

    function solveNotEnough(): void {
        if (source.value) {
            hasMoney(source.value.id, amountCents.value);
        }
    }

    function submit(): void {
        if (!canSubmit.value) {
            return;
        }

        submitting.value = true;

        services.saveSavingsBox({
            ...(creating.value ? getNewBoxRequest() : { accountId: accountId.value }),
            ...toJarRequest(fields.value),
            goalId: goalId.value
        }, creating.value ? requestKey : undefined).then(() => {
            opened.value = false;
            showToast('Savings box saved');
            accountsStore.updateAccountListInvalidState(true);
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to save savings box');
        }).finally(() => {
            submitting.value = false;
        });
    }

    function deleteBox(toAccountId: string): void {
        submitting.value = true;

        services.deleteSavingsBox({
            accountId: accountId.value,
            ...(toAccountId ? { toAccountId, balance: boxBalance.value } : {})
        }).then(() => {
            opened.value = false;
            showToast('Savings box deleted');
            accountsStore.updateAccountListInvalidState(true);
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to delete savings box');
        }).finally(() => {
            submitting.value = false;
        });
    }

    function remove(): void {
        if (boxBalance.value > 0) {
            moveToId.value = parent.value?.id ?? '';
            removing.value = true;
            return;
        }

        showConfirm('Are you sure you want to delete this savings box?', () => deleteBox(''));
    }

    function confirmRemove(): void {
        deleteBox(moveToId.value);
    }

    return {
        opened, submitting, editing, accountId, name, fields, goalId, fromId, amountText, initialDate,
        accountOptions, sourceOptions, creating, source, amountCents, sourceBalance, notEnough, amountError, canSubmit, missing, reloadAccounts, solveNotEnough,
        removing, moveToId, moveOptions, parent, boxBalance, boxYield,
        open, initialUnixTime, submit, remove, confirmRemove
    };
}
