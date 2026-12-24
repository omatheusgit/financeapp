<template>
    <f7-popup push :swipe-to-close="!submitting" :close-by-backdrop-click="!submitting" :opened="opened" @popup:closed="close">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :class="{ disabled: submitting }" :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="tt('Card totals')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSaveCardTotals(rows) || submitting }" :text="tt('Save')" @click="save"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block-title>{{ tt('format.misc.cardTotalsDue', { month: monthLabel }) }}</f7-block-title>
            <f7-block class="text-color-gray">{{ tt('cardTotalsHint') }}</f7-block>
            <template :key="row.accountId" v-for="row in rows">
                <f7-block strong inset v-if="row.openingDebt > 0 && !row.paid">
                    <p class="text-color-orange">{{ row.name }}: {{ tt('format.misc.cardOpeningDebtWarning', { amount: formatCents(row.openingDebt, row.currency) }) }}</p>
                    <f7-button tonal round :class="{ disabled: submitting }" @click="clearOpeningDebt(row)">{{ tt('Clear opening balance') }}</f7-button>
                </f7-block>
                <f7-list strong inset dividers class="margin-vertical-half">
                    <f7-list-input type="text" inputmode="decimal" :label="row.name" placeholder="0,00" :disabled="row.paid || submitting"
                                   :value="texts[row.accountId]" @input="setTotal(row, $event.target.value)"
                                   :info="row.paid ? tt('cardTotalPaid') : row.amount !== 0 ? tt('format.misc.cardTotalCurrent', { total: formatCents(row.amount, row.currency) }) : ''" />
                    <template v-if="!row.configured">
                        <f7-list-input type="number" min="1" max="31" :label="tt('Closing day')" :disabled="submitting"
                                       :value="row.closingDay || ''" @input="row.closingDay = Number($event.target.value)" />
                        <f7-list-input type="number" min="1" max="31" :label="tt('Due day')" :disabled="submitting"
                                       :value="row.dueDay || ''" @input="row.dueDay = Number($event.target.value)" />
                    </template>
                </f7-list>
                <f7-block class="margin-vertical-half" :class="needsDays(row) ? 'text-color-red' : 'text-color-gray'" v-if="!row.configured">{{ tt('cardTotalsNeedDays') }}</f7-block>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { CardResponse } from '@/models/finance_bills.ts';
import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { canSaveCardTotals, needsDays, saveCardTotals, toCardTotalRows, type CardTotalRow } from '@/lib/finance_card_totals.ts';

const props = defineProps<{ opened: boolean, cards: CardResponse[], year: number, month: number, monthLabel: string }>();
const emit = defineEmits<{
    'update:opened': [value: boolean],
    // Something changed on the server: the page reloads.
    changed: [],
    saved: [],
    error: [error: unknown]
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const rows = ref<CardTotalRow[]>([]);
const texts = ref<Record<string, string>>({});
const submitting = ref<boolean>(false);

// The rows are copied only when the popup opens, so a reload of the page keeps what was typed.
watch(() => props.opened, opened => {
    if (opened) {
        rows.value = toCardTotalRows(props.cards);
        texts.value = Object.fromEntries(rows.value.map(row => [row.accountId, row.declared ? (row.declared / 100).toFixed(2).replace('.', ',') : '']));
    }
});

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}

// An empty field removes the informed total.
function setTotal(row: CardTotalRow, text: string): void {
    texts.value[row.accountId] = text;
    row.total = parseAmountTextToCents(text || '0');
}

function close(): void {
    emit('update:opened', false);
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
        close();
        emit('saved');
    }).catch(error => {
        emit('error', error);
    }).finally(() => {
        submitting.value = false;
        emit('changed');
    });
}
</script>
