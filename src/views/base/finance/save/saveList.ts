// What the "Guardar" screens of the computer and the phone read and say about goals and savings boxes.
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';

import { useAccountsStore } from '@/stores/account.ts';

import { DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { AccountCategory } from '@/core/account.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse, SavingsMonthResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { getReserveCoverage, type ReserveCoverage } from '@/lib/finance_reserve.ts';
import { buildYieldByClass } from '@/lib/finance/savings.ts';
import { type SaveItem, type GoalShare, buildSaveList, getPlaceShares, getAssetClassOptions, isSpendableCategory, ownsJar } from '@/lib/finance/save.ts';

export function useSaveList(ui: SaveUi) {
    const { tt, defaultCurrency, formatDate, getAccountName, handleError } = ui;
    const accountsStore = useAccountsStore();

    const loading = ref<boolean>(true);
    const goals = ref<GoalResponse[]>([]);
    const boxes = ref<SavingsBoxResponse[]>([]);
    const closedMonths = ref<SavingsMonthResponse[]>([]);
    const averageExpense = ref<number>(0);
    const showDone = ref<boolean>(false);
    const showArchived = ref<boolean>(false);
    const placeGoal = ref<GoalResponse | null>(null);

    const list = computed(() => buildSaveList(goals.value, boxes.value));
    const shownItems = computed<SaveItem[]>(() => [
        ...list.value.items,
        ...(showDone.value ? list.value.done.map(goal => ({ kind: 'goal' as const, key: `done-${goal.id}`, goal })) : []),
        ...(showArchived.value ? list.value.archived.map(goal => ({ kind: 'goal' as const, key: `archived-${goal.id}`, goal })) : [])
    ]);
    const reserve = computed<ReserveCoverage | null>(() => getReserveCoverage(boxes.value, averageExpense.value, defaultCurrency.value));

    const yieldRows = computed(() => {
        const now = new Date();
        const currentMonth = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
        const { months, series } = buildYieldByClass(closedMonths.value, boxes.value, currentMonth);

        return months.map((month, index) => ({
            month: `${month.slice(5)}/${month.slice(0, 4)}`,
            parts: getAssetClassOptions(tt)
                .map(option => ({ title: option.title, amount: series[option.value][index] ?? 0 }))
                .filter(part => part.amount !== 0),
            total: (series.reserve[index] ?? 0) + (series.fixed_income[index] ?? 0) + (series.variable_income[index] ?? 0)
        })).reverse();
    });

    const placeShares = computed<GoalShare[]>(() => placeGoal.value ? getPlaceShares(goals.value, placeGoal.value.accountId) : []);
    const placeValue = computed<number>(() => {
        const accountId = placeGoal.value?.accountId ?? '';

        return boxes.value.find(box => box.accountId === accountId)?.expected ?? Number(accountsStore.allAccountsMap[accountId]?.balance ?? 0);
    });

    function hasDefaultIcon(icon: string): boolean {
        return !icon || icon === '0' || icon === DEFAULT_ACCOUNT_ICON_ID || icon === AccountCategory.SavingsAccount.defaultAccountIconId;
    }

    function sumShares(shares: readonly GoalShare[]): number {
        return shares.reduce((sum, share) => sum + share.amount, 0);
    }

    function getKind(item: SaveItem): string {
        if (item.kind === 'jar') {
            const purpose = getAssetClassOptions(tt).find(option => option.value === (item.box.assetClass || 'reserve'))?.title;

            return `${tt('save.jar')} · ${purpose}`;
        }

        const parts = [tt(item.box ? 'save.goalWithJar' : 'save.goal')];

        if (item.goal.status !== 'active') {
            parts.push(tt(item.goal.status === 'done' ? 'Goal status done' : 'Goal status archived'));
        } else if (item.goal.targetUnixTime) {
            parts.push(tt('save.until', { date: formatDate(item.goal.targetUnixTime) }));
        }

        return parts.join(' · ');
    }

    // The little pig of each card: asleep with nothing saved, worried when the date passed.
    function getMood(item: SaveItem): 'normal' | 'attention' | 'empty' {
        if (item.kind === 'jar') {
            return item.box.expected > 0 ? 'normal' : 'empty';
        }

        if (!item.goal.progress?.saved) {
            return 'empty';
        }

        return item.goal.progress.overdue && !item.goal.progress.reached ? 'attention' : 'normal';
    }

    function getPlaceText(goal: GoalResponse): string {
        if (goal.placeKind === 'pending') {
            return tt('save.noPlace');
        }

        const name = getAccountName(goal.accountId);
        const text = tt(goal.placeKind === 'jar' ? 'save.inJar' : 'save.inAccount', { name });
        const others = (goal.places ?? []).filter(place => place.accountId !== goal.accountId).length;

        return others ? `${text} +${others}` : text;
    }

    function isReserved(goal: GoalResponse): boolean {
        const account = accountsStore.allAccountsMap[goal.accountId];

        return goal.status === 'active' && goal.placeKind === 'account' && !!goal.progress?.noted
            && !!account && !account.hidden && isSpendableCategory(account.category);
    }

    function getMainAction(goal: GoalResponse): string {
        if (ownsJar(goal)) {
            return tt('save.addToJar');
        }

        return tt(goal.placeKind === 'pending' && !goal.progress?.noted ? 'save.firstDeposit' : 'save.noteAmount');
    }

    function openPlace(goal: GoalResponse): void {
        if (goal.placeKind !== 'pending') {
            placeGoal.value = goal;
        }
    }

    // The reserve block is extra: without the average the page works as before.
    function loadAverageExpense(): void {
        services.getProjection(3).then(response => {
            averageExpense.value = response.data?.result?.averageExpense ?? 0;
        }).catch(() => {
            averageExpense.value = 0;
        });
    }

    function reload(done?: () => void): void {
        loadAverageExpense();
        loading.value = true;

        Promise.all([
            // rejects when nothing changed, which is fine here
            accountsStore.loadAllAccounts({ force: false }),
            services.getAllGoals(),
            services.getAllSavingsBoxes(),
            services.getSavingsMonths()
        ]).then(([, goalsResponse, boxesResponse, monthsResponse]) => {
            goals.value = goalsResponse.data?.result ?? [];
            boxes.value = boxesResponse.data?.result ?? [];
            closedMonths.value = monthsResponse.data?.result ?? [];
        }).catch(error => {
            handleError(error, 'Unable to retrieve goals');
        }).finally(() => {
            loading.value = false;
            done?.();
        });
    }

    function onChanged(): void {
        accountsStore.updateAccountListInvalidState(true);
        reload();
    }

    return {
        loading, goals, boxes, closedMonths, averageExpense, showDone, showArchived, placeGoal, list, shownItems, reserve, yieldRows, placeShares, placeValue, hasDefaultIcon, sumShares, getKind, getMood, getPlaceText, isReserved, getMainAction, openPlace, loadAverageExpense, reload, onChanged
    };
}
