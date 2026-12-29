// Shared state and actions of the first-run onboarding wizard (issue #188), used by the desktop
// dialog and the mobile popup. The pure decisions live in src/lib/onboarding.ts.

import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTourStore } from '@/stores/tour.ts';

import { AccountCategory } from '@/core/account.ts';
import { CategoryType } from '@/core/category.ts';
import { DEFAULT_ACCOUNT_COLOR } from '@/consts/color.ts';
import { Account } from '@/models/account.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';

import services from '@/lib/services.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { getCurrentUserInfo } from '@/lib/userstate.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import {
    isOnboardingDone,
    markOnboardingDone,
    shouldShowOnboarding,
    needsStarterCategories,
    shouldOfferCategoryStep,
    buildStarterCategoryRequest,
    buildStarterIncomeAndTransferRequest,
    getStarterExpenseCategories
} from '@/lib/onboarding.ts';
import { categorizedArrayToPlainArray } from '@/lib/common.ts';
import { localizedPresetCategoriesToTransactionCategoryCreateWithSubCategories } from '@/lib/category.ts';
import { getDefaultOpeningBalanceTime } from '@/lib/finance/opening_balance.ts';

export type OnboardingStepId = 'account' | 'categories' | 'targets';

export const ONBOARDING_ACCOUNT_CATEGORIES: AccountCategory[] = [
    AccountCategory.CheckingAccount,
    AccountCategory.Cash,
    AccountCategory.SavingsAccount
];

export function useOnboardingWizard(onDataCreated?: () => void) {
    const { getCurrentLanguageTag, getAllTransactionDefaultCategories } = useI18n();
    const userStore = useUserStore();
    const accountsStore = useAccountsStore();
    const categoriesStore = useTransactionCategoriesStore();
    const tourStore = useTourStore();

    const visible = ref<boolean>(false);
    const stepIndex = ref<number>(0);
    const submitting = ref<boolean>(false);
    const offerCategories = ref<boolean>(true);
    const createdAccountId = ref<string>('');
    // Error banner of the current step; the views set it, skip() and submit() of the next step clear it.
    const errorText = ref<string>('');

    // Steps whose data is already stored: going back shows them locked so nothing is created twice.
    const savedSteps = ref<OnboardingStepId[]>([]);

    const accountName = ref<string>('');
    const accountCategory = ref<number>(AccountCategory.CheckingAccount.type);
    const accountBalanceText = ref<string>('');

    const starterNames = getStarterExpenseCategories().map(category => category.name);
    const selectedCategoryNames = ref<string[]>([...starterNames]);

    const limitCategoryId = ref<string>('');
    const limitText = ref<string>('');
    const goalName = ref<string>('');
    const goalTargetText = ref<string>('');

    const steps = computed<OnboardingStepId[]>(() => offerCategories.value ? ['account', 'categories', 'targets'] : ['account', 'targets']);
    const currentStep = computed<OnboardingStepId>(() => steps.value[Math.min(stepIndex.value, steps.value.length - 1)]!);
    const isLastStep = computed<boolean>(() => stepIndex.value >= steps.value.length - 1);
    const isStepSaved = computed<boolean>(() => savedSteps.value.includes(currentStep.value));
    const canGoBack = computed<boolean>(() => stepIndex.value > 0 && !submitting.value);
    const expenseCategories = computed<TransactionCategory[]>(() => (categoriesStore.allTransactionCategories[CategoryType.Expense] ?? []).filter(category => category.visible));
    const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

    const accountBalanceCents = computed<number | null>(() => accountBalanceText.value.trim() ? parseAmountTextToCents(accountBalanceText.value) : 0);
    const canSaveAccount = computed<boolean>(() => !!accountName.value.trim() && accountBalanceCents.value !== null);
    const limitCents = computed<number | null>(() => parseAmountTextToCents(limitText.value));
    const goalTargetCents = computed<number | null>(() => parseAmountTextToCents(goalTargetText.value));
    const wantsLimit = computed<boolean>(() => !!limitText.value.trim());
    const wantsGoal = computed<boolean>(() => !!goalName.value.trim() || !!goalTargetText.value.trim());
    const canSaveTargets = computed<boolean>(() => {
        const limitOk = !wantsLimit.value || (!!limitCategoryId.value && limitCents.value !== null && limitCents.value > 0);
        const goalOk = !wantsGoal.value || (!!goalName.value.trim() && goalTargetCents.value !== null && goalTargetCents.value > 0);
        return limitOk && goalOk && (wantsLimit.value || wantsGoal.value);
    });

    // Session tokens are opaque and carry no user id, so the username identifies the user.
    function getUserId(): string | null {
        return getCurrentUserInfo()?.username ?? null;
    }

    async function addStarterCategories(userId: string, categories: Record<number, TransactionCategory[]>): Promise<Record<number, TransactionCategory[]>> {
        const count = Object.values(categories).reduce((total, list) => total + list.length, 0);

        if (!needsStarterCategories(localStorage, userId, count)) {
            return categories;
        }

        try {
            const preset = categorizedArrayToPlainArray(getAllTransactionDefaultCategories(0, getCurrentLanguageTag()));
            await categoriesStore.addCategories({ categories: localizedPresetCategoriesToTransactionCategoryCreateWithSubCategories(preset) });
            return await categoriesStore.loadAllCategories({ force: true });
        } catch {
            // The wizard's category step is the fallback.
            return categories;
        }
    }

    // Decides if the wizard opens. Never throws: a failed check just leaves the wizard closed.
    async function checkAndOpen(): Promise<boolean> {
        const userId = getUserId();

        if (!userId || isOnboardingDone(localStorage, userId)) {
            return false;
        }

        try {
            const [, loadedCategories, limits, goals] = await Promise.all([
                accountsStore.loadAllAccounts({ force: false }),
                categoriesStore.loadAllCategories({ force: false }),
                services.getAllCategoryLimits(),
                services.getAllGoals()
            ]);

            const categories = await addStarterCategories(userId, loadedCategories);

            const show = shouldShowOnboarding(false, {
                accountCount: accountsStore.allPlainAccounts.length,
                limitCount: limits.data.result?.length ?? 0,
                goalCount: goals.data.result?.length ?? 0
            });

            if (show) {
                offerCategories.value = shouldOfferCategoryStep((categories[CategoryType.Expense] ?? []).length);
                stepIndex.value = 0;
                savedSteps.value = [];
                visible.value = true;
            }

            return show;
        } catch {
            return false;
        }
    }

    // True once the wizard created an account, limit or goal, so the home must reload its widgets.
    let createdData = false;

    function finish(): void {
        const userId = getUserId();

        if (userId) {
            markOnboardingDone(localStorage, userId);
        }

        visible.value = false;
        // only a brand-new user gets this far: offer to show them around (#421)
        tourStore.offerIfUnseen();

        if (createdData) {
            createdData = false;
            onDataCreated?.();
        }
    }

    function skip(): void {
        errorText.value = '';

        if (isLastStep.value) {
            finish();
            return;
        }

        stepIndex.value++;
    }

    function back(): void {
        if (canGoBack.value) {
            errorText.value = '';
            stepIndex.value--;
        }
    }

    async function saveAccount(): Promise<void> {
        const balance = accountBalanceCents.value;

        if (!canSaveAccount.value || balance === null) {
            return;
        }

        const category = AccountCategory.valueOf(accountCategory.value) ?? AccountCategory.CheckingAccount;
        const account = Account.createNewAccount(category, defaultCurrency.value, getDefaultOpeningBalanceTime());
        account.name = accountName.value.trim();
        account.numericBalance = balance;

        const saved = await accountsStore.saveAccount({ account, subAccounts: [], isEdit: false, clientSessionId: generateRandomUUID() });
        createdAccountId.value = saved.id;
        createdData = true;
        savedSteps.value.push('account');
        stepIndex.value++;
    }

    async function saveCategories(): Promise<void> {
        if (!selectedCategoryNames.value.length) {
            return;
        }

        const all = categoriesStore.allTransactionCategories;
        const others = buildStarterIncomeAndTransferRequest((all[CategoryType.Income] ?? []).length, (all[CategoryType.Transfer] ?? []).length);

        await categoriesStore.addCategories({ categories: [...buildStarterCategoryRequest(selectedCategoryNames.value), ...others] });
        await categoriesStore.loadAllCategories({ force: true });
        savedSteps.value.push('categories');
        stepIndex.value++;
    }

    async function saveTargets(): Promise<void> {
        if (!canSaveTargets.value) {
            return;
        }

        const now = new Date();

        if (wantsLimit.value && limitCents.value !== null) {
            await services.saveCategoryLimit({
                categoryId: limitCategoryId.value,
                amount: limitCents.value,
                validFromYear: now.getFullYear(),
                validFromMonth: now.getMonth() + 1
            });
            createdData = true;
        }

        if (wantsGoal.value && goalTargetCents.value !== null) {
            createdData = true;
            await services.addGoal({
                name: goalName.value.trim(),
                icon: '0',
                color: DEFAULT_ACCOUNT_COLOR,
                targetAmount: goalTargetCents.value,
                initialAmount: 0,
                targetUnixTime: 0,
                accountId: createdAccountId.value || '0',
                status: 'active',
                displayOrder: 0
            });
        }

        finish();
    }

    // Runs the action of the current step ("Continuar" / "Concluir").
    async function submit(): Promise<void> {
        if (isStepSaved.value) {
            stepIndex.value++;
            return;
        }

        submitting.value = true;

        try {
            if (currentStep.value === 'account') {
                await saveAccount();
            } else if (currentStep.value === 'categories') {
                await saveCategories();
            } else {
                await saveTargets();
            }
        } finally {
            submitting.value = false;
        }
    }

    const canSubmit = computed<boolean>(() => {
        if (submitting.value) {
            return false;
        }

        if (isStepSaved.value) {
            return true;
        }

        switch (currentStep.value) {
            case 'account':
                return canSaveAccount.value;
            case 'categories':
                return selectedCategoryNames.value.length > 0;
            default:
                return canSaveTargets.value;
        }
    });

    return {
        visible, errorText, stepIndex, steps, currentStep, isLastStep, submitting, canSubmit,
        accountName, accountCategory, accountBalanceText, defaultCurrency,
        starterNames, selectedCategoryNames,
        expenseCategories, limitCategoryId, limitText, goalName, goalTargetText,
        checkAndOpen, skip, back, submit, finish, isStepSaved, canGoBack
    };
}
