import { ref, watch, type Ref } from 'vue';

import services from '@/lib/services.ts';
import type { CategoryLimitAverageResponse } from '@/models/finance_limit.ts';

// Loads what the chosen category usually costs, to suggest a limit while the form is open.
// The suggestion is optional: a failed request just shows nothing.
export function useCategoryLimitAverage(categoryId: () => string, open: () => boolean): Ref<CategoryLimitAverageResponse | null> {
    const average = ref<CategoryLimitAverageResponse | null>(null);
    let latest = 0;

    watch([categoryId, open], ([id, isOpen]) => {
        const request = ++latest;
        average.value = null;

        if (!id || !isOpen) {
            return;
        }

        const now = new Date();

        services.getCategoryLimitAverage({ categoryId: id, year: now.getFullYear(), month: now.getMonth() + 1 }).then(response => {
            const result = response.data?.result;

            if (request === latest && result && result.amount > 0) {
                average.value = result;
            }
        }).catch(() => {
            // no suggestion
        });
    });

    return average;
}
