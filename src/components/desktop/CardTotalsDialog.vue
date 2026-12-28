<template>
    <v-dialog width="520" scrollable :persistent="submitting" v-model="show">
        <v-card class="pa-2">
            <template #title>{{ tt('All card totals') }}</template>
            <template #subtitle>{{ tt('format.misc.cardTotalsDue', { month: monthLabel }) }}</template>
            <v-card-text>
                <div class="text-medium-emphasis mb-4">{{ tt('cardTotalsHint') }}</div>
                <div class="mb-5" :key="row.accountId" v-for="row in rows">
                    <v-alert class="mb-3" type="warning" variant="tonal" density="compact" v-if="row.openingDebt > 0 && !row.paid">
                        <div>{{ row.name }}: {{ tt('format.misc.cardOpeningDebtWarning', { amount: formatCents(row.openingDebt, row.currency) }) }}</div>
                        <v-btn class="mt-2" size="small" variant="outlined" :disabled="submitting" @click="clearOpeningDebt(row)">{{ tt('Clear opening balance') }}</v-btn>
                    </v-alert>
                    <amount-input :label="row.name" :currency="row.currency" :show-currency="true" :disabled="row.paid || submitting"
                                  :persistent-placeholder="true" :model-value="row.total ?? 0"
                                  @update:model-value="row.total = $event" />
                    <div class="text-caption text-medium-emphasis mt-1" v-if="row.paid">{{ tt('cardTotalPaid') }}</div>
                    <div class="text-caption text-medium-emphasis mt-1" v-else-if="row.amount !== 0">{{ tt('format.misc.cardTotalCurrent', { total: formatCents(row.amount, row.currency) }) }}</div>
                    <template v-if="!row.configured">
                        <v-row class="mt-1">
                            <v-col cols="6">
                                <v-text-field type="number" min="1" max="31" :label="tt('Closing day')" :disabled="submitting"
                                              :model-value="row.closingDay || ''" @update:model-value="row.closingDay = Number($event)" />
                            </v-col>
                            <v-col cols="6">
                                <v-text-field type="number" min="1" max="31" :label="tt('Due day')" :disabled="submitting"
                                              :model-value="row.dueDay || ''" @update:model-value="row.dueDay = Number($event)" />
                            </v-col>
                        </v-row>
                        <div class="text-caption" :class="needsDays(row) ? 'text-error' : 'text-medium-emphasis'">{{ tt('cardTotalsNeedDays') }}</div>
                    </template>
                </div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="show = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSaveCardTotals(rows) || submitting" @click="save">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { CardResponse } from '@/models/finance_bills.ts';
import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { canSaveCardTotals, needsDays, saveCardTotals, toCardTotalRows, type CardTotalRow } from '@/lib/finance_card_totals.ts';

const props = defineProps<{ cards: CardResponse[], year: number, month: number, monthLabel: string }>();
const emit = defineEmits<{
    // Something changed on the server: the page reloads.
    changed: [],
    saved: [],
    error: [error: unknown]
}>();
const show = defineModel<boolean>({ required: true });

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const rows = ref<CardTotalRow[]>([]);
const submitting = ref<boolean>(false);

// The rows are copied only when the dialog opens, so a reload of the page keeps what was typed.
watch(show, opened => {
    if (opened) {
        rows.value = toCardTotalRows(props.cards);
    }
});

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}

function clearOpeningDebt(row: CardTotalRow): void {
    submitting.value = true;

    services.deleteTransaction({ id: row.openingTransactionId }).then(() => {
        row.openingDebt = 0;
        emit('changed');
    }).catch(error => {
        emit('error', error);
    }).finally(() => {
        submitting.value = false;
    });
}

function save(): void {
    if (submitting.value || !canSaveCardTotals(rows.value)) {
        return;
    }

    submitting.value = true;

    saveCardTotals(rows.value, props.year, props.month, services).then(() => {
        show.value = false;
        emit('saved');
    }).catch(error => {
        emit('error', error);
    }).finally(() => {
        submitting.value = false;
        emit('changed');
    });
}
</script>
