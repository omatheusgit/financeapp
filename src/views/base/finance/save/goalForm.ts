// Shared by the computer and the phone "Guardar" screens.
import { AccountCategory } from '@/core/account.ts';
import { ref, computed } from 'vue';

import type { SaveUi } from './ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { DEFAULT_ACCOUNT_ICON_ID } from '@/consts/icon.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { GoalResponse, GoalStatus } from '@/models/finance_goal.ts';
import type { SavingsBoxResponse } from '@/models/finance_savings.ts';
import services from '@/lib/services.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { withLinkedAccount } from '@/lib/finance/linked.ts';
import { CHALLENGE_WEEKS, getChallengeEndDate, getChallengeTarget, getChallengeWeekAmount } from '@/lib/finance/challenge52.ts';
import { targetDateToUnixTime, unixTimeToTargetDate } from '@/lib/finance/goals.ts';
import { type GoalPlaceChoice, getJarUse, isAmountWithoutPlace, ownsJar } from '@/lib/finance/save.ts';
import { type JarFields, emptyJarFields, canSaveJarFields, toJarRequest, centsToText } from '@/lib/finance/save.ts';
import { useMissingMoney } from './missingMoney.ts';

export function useSaveGoalForm(ui: SaveUi, props: { readonly goals: GoalResponse[], readonly boxes: SavingsBoxResponse[] }, emit: (name: 'changed') => void) {
    const { tt, showToast, showConfirm, defaultCurrency, formatCents, handleError } = ui;
    const accountsStore = useAccountsStore();
    const { missing, hasMoney, reloadAccounts } = useMissingMoney();

    const opened = ref<boolean>(false);
    const submitting = ref<boolean>(false);
    const editing = ref<GoalResponse | null>(null);
    const name = ref<string>('');
    const targetText = ref<string>('');
    const targetDate = ref<string>('');
    const status = ref<GoalStatus>('active');
    const icon = ref<string>(DEFAULT_ACCOUNT_ICON_ID);
    const color = ref<string>(DEFAULT_ACCOUNT_COLOR);
    const choice = ref<GoalPlaceChoice>('');
    const accountId = ref<string>('');
    const jarId = ref<string>('');
    const ownerText = ref<string>('');
    const initialText = ref<string>('');
    const jarFields = ref<JarFields>(emptyJarFields());
    const haveText = ref<string>('');
    const haveFrom = ref<string>('');
    const challengeBaseText = ref<string>('');
    const challengeOpen = ref<boolean>(false);
    // one key per opening of the form, so tapping "Salvar" again never creates a second goal and box
    let requestKey = '';

    const previousInitial = computed<number>(() => editing.value?.initialAmount ?? 0);

    const choices = computed<{ value: GoalPlaceChoice, title: string, hint: string }[]>(() => {
        const all: { value: GoalPlaceChoice, title: string, hint: string }[] = [];

        if (!editing.value) {
            all.push({ value: 'newJar', title: tt('save.place.newJar'), hint: tt('save.place.newJarHint') });
        }

        if (props.boxes.length) {
            all.push({ value: 'jar', title: tt('save.place.jar'), hint: '' });
        }

        all.push({ value: 'account', title: tt('save.place.account'), hint: tt('save.place.accountHint') });

        // a goal that already has money somewhere does not go back to having no place
        if (!editing.value || editing.value.placeKind === 'pending' || !editing.value.progress?.noted) {
            all.push({ value: 'pending', title: tt('save.place.pending'), hint: editing.value ? '' : tt('save.place.pendingHint') });
        }

        return all;
    });

    const sourceAccounts = computed(() => accountsStore.allVisiblePlainAccounts
        .filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category) && account.currency === defaultCurrency.value));

    const placeAccounts = computed(() => {
        const boxIds = new Set(props.boxes.map(box => box.accountId));
        const accounts = accountsStore.allVisiblePlainAccounts.filter(account => account.isAsset && AccountCategory.countsInNetWorth(account.category) && !boxIds.has(account.id));

        return withLinkedAccount(accounts, accountId.value, accountsStore.allAccountsMap);
    });

    const jarUse = computed(() => getJarUse(props.goals, jarId.value, editing.value?.id ?? ''));
    const jarOwner = computed<GoalResponse | undefined>(() => choice.value === 'jar' && jarId.value ? jarUse.value.owner : undefined);
    const samePlace = computed<boolean>(() => !!editing.value && choice.value === getChoice(editing.value)
        && (choice.value === 'account' ? accountId.value === editing.value.accountId : choice.value !== 'jar' || jarId.value === editing.value.accountId));
    // the goal takes the whole box only when no other goal uses it
    const linksJar = computed<boolean>(() => choice.value === 'jar' && !!jarId.value && !samePlace.value && !jarUse.value.owner && !jarUse.value.shared);
    const showAlreadySaved = computed<boolean>(() => {
        switch (choice.value) {
            case 'account':
                return true;
            case 'jar':
                return !!jarId.value && !linksJar.value && !(samePlace.value && ownsJar(editing.value!));
            case 'pending':
                return previousInitial.value > 0;
            default:
                return false;
        }
    });

    const targetCents = computed<number | null>(() => parseAmountTextToCents(targetText.value));
    const initialCents = computed<number | null>(() => initialText.value.trim() ? parseAmountTextToCents(initialText.value) : 0);
    const haveCents = computed<number>(() => haveText.value.trim() ? parseAmountTextToCents(haveText.value) ?? 0 : 0);
    const ownerCents = computed<number | null>(() => ownerText.value.trim() ? parseAmountTextToCents(ownerText.value) : null);
    const valueWithoutPlace = computed<boolean>(() => isAmountWithoutPlace(choice.value, initialCents.value ?? 0, previousInitial.value));

    const canSubmit = computed<boolean>(() => {
        const target = targetCents.value;

        if (!name.value.trim() || name.value.trim().length > 255
            || target === null || target < 1 || target > TRANSACTION_MAX_AMOUNT
            || (targetDate.value && targetDateToUnixTime(targetDate.value) <= 0)) {
            return false;
        }

        if (showAlreadySaved.value) {
            const initial = initialCents.value;

            if (initial === null || initial < 0 || initial > TRANSACTION_MAX_AMOUNT || valueWithoutPlace.value) {
                return false;
            }
        }

        switch (choice.value) {
            case 'account':
                return !!accountId.value;
            case 'jar':
                return !!jarId.value && (!jarOwner.value || (ownerCents.value !== null && ownerCents.value >= 0));
            case 'newJar':
                return canSaveJarFields(jarFields.value)
                    && (!haveText.value.trim() || parseAmountTextToCents(haveText.value) !== null)
                    && haveCents.value >= 0 && haveCents.value <= TRANSACTION_MAX_AMOUNT
                    && (!haveCents.value || !!haveFrom.value);
            case 'pending':
                return true;
            default:
                return false;
        }
    });

    const challengeBaseCents = computed<number | null>(() => {
        const cents = parseAmountTextToCents(challengeBaseText.value);
        return cents && cents > 0 ? cents : null;
    });
    const challengeHint = computed<string>(() => {
        const base = challengeBaseCents.value;

        return base ? tt('challengeHint', {
            first: formatCents(getChallengeWeekAmount(base, 1)),
            last: formatCents(getChallengeWeekAmount(base, CHALLENGE_WEEKS)),
            total: formatCents(getChallengeTarget(base))
        }) : tt('challengeHintEmpty');
    });

    // Fills the new goal with the 52-week challenge: name, target amount and a date 52 weeks away.
    function applyChallenge(): void {
        const base = challengeBaseCents.value;

        if (!base) {
            return;
        }

        name.value = tt('challengeGoalName');
        targetText.value = centsToText(getChallengeTarget(base));
        targetDate.value = getChallengeEndDate(new Date());
    }

    function getChoice(goal: GoalResponse): GoalPlaceChoice {
        switch (goal.placeKind) {
            case 'jar':
                return 'jar';
            case 'account':
                return 'account';
            default:
                return 'pending';
        }
    }

    function open(goal?: GoalResponse): void {
        editing.value = goal ?? null;
        name.value = goal?.name ?? '';
        targetText.value = centsToText(goal?.targetAmount ?? 0);
        targetDate.value = unixTimeToTargetDate(goal?.targetUnixTime ?? 0);
        status.value = goal?.status ?? 'active';
        icon.value = goal?.icon && goal.icon !== '0' ? goal.icon : DEFAULT_ACCOUNT_ICON_ID;
        color.value = goal?.color || DEFAULT_ACCOUNT_COLOR;
        choice.value = goal ? getChoice(goal) : '';
        accountId.value = goal?.placeKind === 'account' ? goal.accountId : '';
        jarId.value = goal?.placeKind === 'jar' ? goal.accountId : '';
        ownerText.value = '';
        initialText.value = centsToText(goal?.initialAmount ?? 0);
        // money for a goal is not the emergency reserve unless the person says so
        jarFields.value = { ...emptyJarFields(), assetClass: 'fixed_income' };
        haveText.value = '';
        haveFrom.value = '';
        challengeBaseText.value = '';
        challengeOpen.value = false;
        requestKey = generateRandomUUID();
        opened.value = true;
    }

    async function submit(): Promise<void> {
        const target = targetCents.value;

        if (!canSubmit.value || target === null) {
            return;
        }

        const goal = editing.value;
        const fields = {
            name: name.value.trim(),
            icon: icon.value,
            color: color.value,
            targetAmount: target,
            initialAmount: showAlreadySaved.value ? initialCents.value ?? 0 : previousInitial.value,
            targetUnixTime: targetDate.value ? targetDateToUnixTime(targetDate.value) : 0,
            status: status.value,
            displayOrder: goal?.displayOrder ?? 0
        };
        const fromAccount = haveFrom.value && haveFrom.value !== 'bank' ? haveFrom.value : '';
        const place = choice.value === 'account' ? accountId.value : (choice.value === 'jar' ? jarId.value : '0');

        submitting.value = true;

        if (choice.value === 'newJar' && fromAccount && !await hasMoney(fromAccount, haveCents.value)) {
            submitting.value = false;
            return;
        }

        const request = choice.value === 'newJar' ? services.addGoalWithJar({
            ...fields,
            jar: {
                name: fields.name.slice(0, 64),
                currency: defaultCurrency.value,
                ...toJarRequest(jarFields.value),
                initialBalance: fromAccount ? 0 : haveCents.value,
                fromAccountId: fromAccount || '0',
                transferAmount: fromAccount ? haveCents.value : 0
            }
        }, requestKey) : (goal ? services.modifyGoal : services.addGoal)({
            ...fields,
            id: goal?.id,
            accountId: place,
            wholeJar: linksJar.value ? true : undefined,
            jarOwnerAmount: jarOwner.value ? ownerCents.value ?? 0 : undefined
        });

        request.then(() => {
            opened.value = false;
            showToast('Goal saved');
            emit('changed');
        }).catch(error => {
            handleError(error, 'Unable to save goal');
        }).finally(() => {
            submitting.value = false;
        });
    }

    function remove(): void {
        const goal = editing.value;

        if (!goal) {
            return;
        }

        showConfirm('Are you sure you want to delete this goal?', () => {
            services.deleteGoal({ id: goal.id }).then(() => {
                opened.value = false;
                showToast('Goal deleted');
                emit('changed');
            }).catch(error => {
                handleError(error, 'Unable to delete goal');
            });
        });
    }

    return {
        missing,
        reloadAccounts,
        opened,
        submitting,
        editing,
        name,
        targetText,
        targetDate,
        status,
        icon,
        color,
        choice,
        accountId,
        jarId,
        ownerText,
        initialText,
        jarFields,
        haveText,
        haveFrom,
        challengeBaseText,
        challengeOpen,
        previousInitial,
        choices,
        sourceAccounts,
        placeAccounts,
        jarUse,
        jarOwner,
        samePlace,
        linksJar,
        showAlreadySaved,
        targetCents,
        initialCents,
        haveCents,
        ownerCents,
        valueWithoutPlace,
        canSubmit,
        challengeBaseCents,
        challengeHint,
        applyChallenge,
        getChoice,
        open,
        submit,
        remove
    };
}
