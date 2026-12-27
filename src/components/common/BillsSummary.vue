<template>
    <div class="bills-summary">
        <div class="bills-summary__tile">
            <div class="bills-summary__label">{{ tt('Still to pay this month') }}<slot name="to-pay-tip" /></div>
            <div class="bills-summary__value" v-if="entries.length > 0">
                <span :key="entry.currency" v-for="entry in entries" class="bills-summary__amount bills-text-expense">{{ formatCents(entry.cents, entry.currency) }}</span>
            </div>
            <div class="bills-summary__value bills-summary__value--muted" v-else>{{ tt('Nothing to pay this month') }}</div>
            <div class="bills-summary__hint" v-if="summary.openCount > 0">{{ tt('format.misc.billsOpenCount', { count: summary.openCount }) }}</div>
        </div>
        <div class="bills-summary__tile">
            <div class="bills-summary__label">{{ tt('Overdue') }}</div>
            <div class="bills-summary__value" :class="{ 'bills-text-expense': summary.overdueCount > 0, 'bills-summary__value--muted': summary.overdueCount < 1 }">
                {{ summary.overdueCount > 0 ? tt('format.misc.billsOverdueCount', { count: summary.overdueCount }) : tt('Nothing overdue') }}
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useUserStore } from '@/stores/user.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import type { BillsSummary } from '@/lib/bills_calendar.ts';

const props = defineProps<{
    summary: BillsSummary;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
const userStore = useUserStore();

// The default currency comes first; other currencies follow in a stable order.
const entries = computed(() => {
    const defaultCurrency = userStore.currentUserDefaultCurrency;

    return Object.entries(props.summary.toPayByCurrency)
        .filter(([, cents]) => cents > 0)
        .map(([currency, cents]) => ({ currency, cents }))
        .sort((a, b) => Number(b.currency === defaultCurrency) - Number(a.currency === defaultCurrency) || a.currency.localeCompare(b.currency));
});

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}
</script>

<style>
.bills-text-expense {
    color: #c62a2f;
}

.dark .bills-text-expense,
.v-theme--dark .bills-text-expense {
    color: var(--ebk-dark-expense);
}

.bills-summary {
    display: grid;
    grid-template-columns: 3fr 2fr;
    gap: 12px;
}

.bills-summary__tile {
    border-radius: 16px;
    padding: 14px 16px;
    background: color-mix(in srgb, var(--f7-theme-color, rgb(var(--v-theme-primary, 47, 76, 192))) 9%, transparent);
    min-width: 0;
}

.bills-summary__label {
    font-size: 13px;
    opacity: 0.75;
}

.bills-summary__value {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 12px;
    margin-top: 4px;
    font-size: 22px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    line-height: 1.25;
}

.bills-summary__value--muted {
    font-size: 15px;
    font-weight: 600;
    opacity: 0.75;
    padding: 3px 0;
}

.bills-summary__hint {
    margin-top: 2px;
    font-size: 12px;
    opacity: 0.7;
}

@media (max-width: 480px) {
    .bills-summary {
        gap: 8px;
    }

    .bills-summary__tile {
        padding: 12px;
    }

    .bills-summary__value {
        font-size: 18px;
    }
}
</style>
