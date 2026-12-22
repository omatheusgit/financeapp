import { computed, ref, watch, type ComputedRef } from 'vue';

import services from '@/lib/services.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { Transaction } from '@/models/transaction.ts';
import type { TransactionTemplate } from '@/models/transaction_template.ts';

const DELAY_MS = 500;

export interface CategorySuggestion {
    readonly categoryId: string;
    readonly name: string;
}

// While a new expense or income is typed, offers the category the user gave to the same
// description before. It never changes the form by itself.
export function useCategorySuggestion(transaction: () => Transaction | TransactionTemplate, active: () => boolean): {
    suggestion: ComputedRef<CategorySuggestion | null>,
    applySuggestion: () => void
} {
    const categoriesStore = useTransactionCategoriesStore();
    const suggestedId = ref<string>('');
    let timer: ReturnType<typeof setTimeout> | undefined;
    let latest = 0;

    watch(() => [active(), transaction().type, transaction().comment] as const, ([isActive, type, comment]) => {
        const request = ++latest;
        const text = (comment ?? '').trim();

        clearTimeout(timer);
        suggestedId.value = '';

        if (!isActive || text.length < 3 || (type !== TransactionType.Expense && type !== TransactionType.Income)) {
            return;
        }

        timer = setTimeout(() => {
            services.getSuggestedCategory({ comment: text.slice(0, 255), type }).then(response => {
                const id = response.data?.result?.categoryId;

                if (request === latest && id && id !== '0') {
                    suggestedId.value = id;
                }
            }).catch(() => {
                // no suggestion
            });
        }, DELAY_MS);
    });

    const suggestion = computed<CategorySuggestion | null>(() => {
        const current = transaction();
        const selected = current.type === TransactionType.Income ? current.incomeCategoryId : current.expenseCategoryId;
        const category = categoriesStore.allTransactionCategoriesMap[suggestedId.value];

        if (!category || selected === category.id) {
            return null;
        }

        return { categoryId: category.id, name: category.name };
    });

    function applySuggestion(): void {
        const value = suggestion.value;

        if (!value) {
            return;
        }

        if (transaction().type === TransactionType.Income) {
            transaction().incomeCategoryId = value.categoryId;
        } else {
            transaction().expenseCategoryId = value.categoryId;
        }
    }

    return { suggestion, applySuggestion };
}
