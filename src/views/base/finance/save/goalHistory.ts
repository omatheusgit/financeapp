// Shared by the computer and the phone "Guardar" screens.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import type { GoalResponse, GoalContributionResponse } from '@/models/finance_goal.ts';
import services from '@/lib/services.ts';
import { groupContributionsByMonth } from '@/lib/finance/goals.ts';

export function useSaveGoalHistory(ui: SaveUi, emit: (name: 'changed') => void) {
    const { tt, formatDate, handleError } = ui;
    const accountsStore = useAccountsStore();

    const opened = ref<boolean>(false);
    const loading = ref<boolean>(false);
    const goal = ref<GoalResponse | null>(null);
    const contributions = ref<GoalContributionResponse[]>([]);
    const months = computed(() => groupContributionsByMonth(contributions.value));

    function formatMonthKey(month: string): string {
        const [year, monthNumber] = month.split('-');
        return `${monthNumber}/${year}`;
    }

    function getTitle(item: GoalContributionResponse): string {
        if (item.transactionFound) {
            return item.comment || formatDate(item.transactionTime);
        }

        if (item.accountId && item.accountId !== '0') {
            return accountsStore.allAccountsMap[item.accountId]?.name ?? '';
        }

        return tt('Transaction not found');
    }

    function getSubtitle(item: GoalContributionResponse): string {
        const parts: string[] = [formatDate(item.transactionFound ? item.transactionTime : item.createdUnixTime)];

        if (item.transactionFound && item.accountId && item.accountId !== '0') {
            parts.push(accountsStore.allAccountsMap[item.accountId]?.name ?? '');
        }

        return parts.filter(Boolean).join(' · ');
    }

    function load(target: GoalResponse): Promise<void> {
        loading.value = true;

        return services.getGoalContributions({ goalId: target.id }).then(response => {
            contributions.value = response.data?.result ?? [];
        }).catch(error => {
            handleError(error, 'Unable to retrieve linked transactions');
        }).finally(() => {
            loading.value = false;
        });
    }

    function open(target: GoalResponse): void {
        goal.value = target;
        contributions.value = [];
        opened.value = true;
        load(target);
    }

    function remove(item: GoalContributionResponse): void {
        const target = goal.value;

        if (!target) {
            return;
        }

        services.deleteGoalContribution({ id: item.id }).then(() => {
            emit('changed');
            return load(target);
        }).catch(error => {
            handleError(error, 'Unable to remove linked transaction');
        });
    }

    return {
        opened,
        loading,
        goal,
        contributions,
        months,
        formatMonthKey,
        getTitle,
        getSubtitle,
        load,
        open,
        remove
    };
}
