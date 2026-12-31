// Deleting an investment, shared by the computer and the phone: with money in it, the person says
// where it goes, as when a savings box is deleted.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import type { InvestmentResponse } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import { useInvestmentAccounts } from './accounts.ts';
import { useInvestmentRefresh } from './refresh.ts';

export function useInvestmentRemove(ui: SaveUi, emit: (name: 'changed') => void) {
    const { showToast, handleError } = ui;
    const refresh = useInvestmentRefresh();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const holding = ref<InvestmentResponse | null>(null);
    const moving = ref<boolean>(false);
    const moveToId = ref<string>('');

    const currency = computed<string>(() => holding.value?.currency ?? ui.defaultCurrency.value);
    const { accountOptions } = useInvestmentAccounts(() => currency.value, () => holding.value?.accountId ?? '');
    const hasMoney = computed<boolean>(() => (holding.value?.value ?? 0) > 0);
    const canSubmit = computed<boolean>(() => !!holding.value && (!moving.value || !!moveToId.value));

    function open(target: InvestmentResponse): void {
        holding.value = target;
        moving.value = false;
        moveToId.value = '';
        submitting.value = false;
        opened.value = true;
    }

    function setMoving(value: boolean): void {
        moving.value = value;
        moveToId.value = '';
    }

    function submit(): void {
        const target = holding.value;

        if (!target || !canSubmit.value || submitting.value) {
            return;
        }

        submitting.value = true;

        services.deleteInvestment({
            accountId: target.accountId,
            ...(moving.value ? { toAccountId: moveToId.value, balance: target.value } : {})
        }).then(() => {
            opened.value = false;
            showToast('investments.deleted');
            refresh();
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to delete the investment');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, holding, moving, moveToId, currency, accountOptions, hasMoney, canSubmit, open, setMoving, submit };
}
