// Shared by the computer and the phone "Guardar" screens.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { SavingsBoxResponse, SavingsCheckKind, SavingsSuggestionResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { centsToText } from '@/lib/finance/save.ts';

export function useSaveJarCheck(ui: SaveUi, emit: (name: 'changed') => void) {
    const { tt, showToast, formatCents, handleError } = ui;
    const accountsStore = useAccountsStore();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const checkBox = ref<SavingsBoxResponse | null>(null);
    const check = ref<{ valueText: string, kind: SavingsCheckKind | '', otherAccountId: string }>({ valueText: '', kind: '', otherAccountId: '' });
    const suggestion = ref<SavingsSuggestionResponse | null>(null);

    const otherAccountOptions = computed(() => {
        const box = checkBox.value;
        return accountsStore.allVisiblePlainAccounts
            .filter(account => !!box && account.id !== box.accountId && account.currency === box.currency)
            .map(account => ({ id: account.id, name: account.name }));
    });

    const typedCents = computed<number | null>(() => parseAmountTextToCents(check.value.valueText));
    const canCompare = computed<boolean>(() => {
        const v = typedCents.value;
        return !!checkBox.value && v !== null && v >= 0 && v <= TRANSACTION_MAX_AMOUNT;
    });
    const canConfirm = computed<boolean>(() => {
        const k = check.value.kind;
        if (!suggestion.value || !k || !suggestion.value.allowed.includes(k)) {
            return false;
        }
        return k === 'deposit' || k === 'withdrawal' ? !!check.value.otherAccountId : true;
    });

    function checkKindLabel(kind: SavingsCheckKind): string {
        switch (kind) {
            case 'yield':
                return tt('It was yield');
            case 'deposit':
                return tt('It was a deposit I did not record');
            case 'withdrawal':
                return tt('It was a withdrawal I did not record');
            default:
                return tt('The value is right');
        }
    }

    function formatSignedCents(cents: number, currency?: string): string {
        return (cents > 0 ? '+' : '') + formatCents(cents, currency);
    }

    function open(box: SavingsBoxResponse): void {
        checkBox.value = box;
        check.value = { valueText: centsToText(box.expected) || '0,00', kind: '', otherAccountId: '' };
        suggestion.value = null;
        opened.value = true;
    }

    function onValueInput(text: string): void {
        check.value.valueText = text;
        suggestion.value = null;
    }

    function compare(): void {
        const box = checkBox.value;
        const value = typedCents.value;

        if (!canCompare.value || !box || value === null) {
            return;
        }

        submitting.value = true;

        services.checkSavingsBox({ accountId: box.accountId, value }).then(response => {
            const result = response.data?.result ?? null;
            suggestion.value = result;
            check.value.kind = result?.kind ?? '';
            check.value.otherAccountId = '';
        }).catch(error => {
            handleError(error, 'Unable to compare the value');
        }).finally(() => {
            submitting.value = false;
        });
    }

    function confirmCheck(): void {
        const box = checkBox.value;
        const s = suggestion.value;
        const kind = check.value.kind;

        if (!canConfirm.value || !box || !s || !kind) {
            return;
        }

        submitting.value = true;

        services.confirmSavingsBoxCheck({
            accountId: box.accountId,
            value: s.typedValue,
            recordedBalance: s.recordedBalance,
            kind,
            categoryId: '0',
            otherAccountId: check.value.otherAccountId || '0',
            unixTime: 0
        }).then(() => {
            opened.value = false;
            showToast('Savings box value updated');
            return accountsStore.loadAllAccounts({ force: true }).then(() => emit('changed'), () => emit('changed'));
        }).catch(error => {
            handleError(error, 'Unable to update the value');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return {
        opened,
        submitting,
        checkBox,
        check,
        suggestion,
        otherAccountOptions,
        typedCents,
        canCompare,
        canConfirm,
        checkKindLabel,
        formatSignedCents,
        open,
        onValueInput,
        compare,
        confirmCheck
    };
}
