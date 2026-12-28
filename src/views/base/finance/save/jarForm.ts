// Shared by the computer and the phone "Guardar" screens.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { NEW_SAVINGS_ACCOUNT, createSavingsAccount } from '@/views/base/finance/savingsNewAccount.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';
import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, todayDate } from '@/lib/finance/save.ts';

export function useSaveJarForm(ui: SaveUi, props: { readonly boxes: SavingsBoxResponse[] }, emit: (name: 'changed') => void) {
    const { showToast, showConfirm, defaultCurrency, handleError } = ui;
    const accountsStore = useAccountsStore();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const editing = ref<boolean>(false);
    const accountId = ref<string>('');
    const newAccountName = ref<string>('');
    const fields = ref<JarFields>(emptyJarFields());
    const goalId = ref<string>('0');
    const initialText = ref<string>('');
    const initialDate = ref<string>(todayDate());

    // A box can sit on a hidden account, so editing lists every account; a new box only the free visible assets.
    const accountOptions = computed(() => {
        if (editing.value) {
            return accountsStore.allPlainAccounts;
        }

        const used = new Set(props.boxes.map(box => box.accountId));
        return accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && !used.has(account.id));
    });

    const initialParsed = computed<number | null>(() => initialText.value.trim() ? parseAmountTextToCents(initialText.value) : 0);
    const initialCents = computed<number>(() => initialParsed.value ?? 0);
    const initialError = computed<boolean>(() => !editing.value && initialParsed.value === null);

    const canSubmit = computed<boolean>(() => !!accountId.value
        && (accountId.value !== NEW_SAVINGS_ACCOUNT || !!newAccountName.value.trim())
        && !initialError.value && initialCents.value <= TRANSACTION_MAX_AMOUNT
        && canSaveJarFields(fields.value));

    function open(box?: SavingsBoxResponse): void {
        editing.value = !!box;
        accountId.value = box?.accountId ?? '';
        newAccountName.value = '';
        goalId.value = box?.goalId || '0';
        initialText.value = '';
        initialDate.value = todayDate();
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
        if (initialCents.value <= 0 || !initialDate.value || initialDate.value >= todayDate()) {
            return 0;
        }

        const ms = new Date(`${initialDate.value}T12:00:00`).getTime();
        return Number.isNaN(ms) ? 0 : Math.floor(ms / 1000);
    }

    function submit(): void {
        if (!canSubmit.value) {
            return;
        }

        submitting.value = true;

        const accountReady = accountId.value === NEW_SAVINGS_ACCOUNT
            ? createSavingsAccount(newAccountName.value, defaultCurrency.value).then(id => { accountId.value = id; })
            : Promise.resolve();

        accountReady.then(() => services.saveSavingsBox({
            accountId: accountId.value,
            ...toJarRequest(fields.value),
            goalId: goalId.value,
            initialBalance: editing.value ? 0 : initialCents.value,
            initialUnixTime: editing.value ? 0 : initialUnixTime()
        })).then(() => {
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

    function remove(): void {
        showConfirm('Are you sure you want to delete this savings box?', () => {
            services.deleteSavingsBox({ accountId: accountId.value }).then(() => {
                opened.value = false;
                showToast('Savings box deleted');
                emit('changed');
            }).catch(error => {
                handleError(error, 'Unable to delete savings box');
            });
        });
    }

    return {
        opened,
        submitting,
        editing,
        accountId,
        newAccountName,
        fields,
        goalId,
        initialText,
        initialDate,
        accountOptions,
        initialParsed,
        initialCents,
        initialError,
        canSubmit,
        open,
        initialUnixTime,
        submit,
        remove
    };
}
