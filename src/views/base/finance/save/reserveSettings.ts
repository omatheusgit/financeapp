// The form of the emergency reserve settings, shared by the computer and the phone.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useFinanceAchievementsStore } from '@/stores/financeAchievements.ts';
import type { ReserveResponse } from '@/models/finance_reserve.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';
import { getReserveSettings } from '@/lib/finance_reserve.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { centsToText } from '@/lib/finance/save.ts';

export function useReserveSettings(ui: SaveUi, emit: (name: 'changed') => void) {
    const { tt, showToast, formatCents, handleError } = ui;
    const achievementsStore = useFinanceAchievementsStore();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const suggestedCost = ref<number>(0);
    const form = ref<{ costText: string, greenText: string, fullText: string }>({ costText: '', greenText: '', fullText: '' });

    // an empty field means no confirmed cost, as zero does
    const settings = computed(() => getReserveSettings(form.value.costText.trim() ? parseAmountTextToCents(form.value.costText) : 0,
        form.value.greenText, form.value.fullText));

    const suggestion = computed<string>(() => suggestedCost.value > 0 ? tt('reserve.suggestion', { amount: formatCents(suggestedCost.value) }) : '');

    function open(reserve: ReserveResponse): void {
        suggestedCost.value = reserve.suggestedCost;
        form.value = {
            costText: centsToText(reserve.ownerCost ? reserve.monthlyCost : reserve.suggestedCost),
            greenText: String(reserve.greenMonths),
            fullText: String(reserve.fullMonths)
        };
        submitting.value = false;
        opened.value = true;
    }

    function save(): void {
        const request = settings.value;

        if (!request || submitting.value) {
            return;
        }

        submitting.value = true;

        services.saveReserveSettings(request).then(() => {
            opened.value = false;
            showToast('reserve.saved');
            emit('changed');
            // a confirmed cost may reach a milestone, which is announced once
            achievementsStore.loadAchievements().catch(error => logger.warn('failed to load the achievements after the reserve settings', error));
        }).catch(error => {
            handleError(error, 'reserve.saveFailed');
        }).finally(() => {
            submitting.value = false;
        });
    }

    return { opened, submitting, form, settings, suggestion, open, save };
}
