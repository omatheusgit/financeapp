<template>
    <div class="statement-check">
        <p class="statement-check__hint">{{ tt('statementCheckHint') }}</p>

        <label class="statement-check__file">
            <span>{{ file ? file.name : tt('Choose the statement PDF') }}</span>
            <input type="file" accept="application/pdf,.pdf" :disabled="checking" @change="onFileChange" />
        </label>

        <button type="button" class="statement-check__run" :disabled="!file || checking" @click="runCheck">
            {{ checking ? tt('Checking...') : tt('Check statement') }}
        </button>

        <template v-if="result">
            <div class="statement-check__totals">
                <div><span>{{ tt('Statement total') }}</span><strong>{{ formatCents(result.statementTotal) }}</strong></div>
                <div><span>{{ tt('Total in the app') }}</span><strong>{{ formatCents(result.appTotal) }}</strong></div>
                <div><span>{{ tt('Difference') }}</span><strong :class="{ 'statement-check__bad': result.difference !== 0 }">{{ formatCents(result.difference) }}</strong></div>
            </div>
            <p class="statement-check__hint" v-if="result.linesRead < 1">{{ tt('No transaction lines were found in this PDF') }}</p>

            <section class="statement-check__group" v-for="group in groups" :key="group.key">
                <h4>{{ group.title }} ({{ group.items.length }})</h4>
                <p class="statement-check__empty" v-if="group.items.length < 1">{{ tt('Nothing here') }}</p>
                <ul v-else>
                    <li :key="index" v-for="(item, index) in group.items">
                        <span class="statement-check__date">{{ item.date }}</span>
                        <span class="statement-check__desc">{{ item.description }}<template v-if="item.installment"> · {{ item.installment }}</template></span>
                        <span class="statement-check__amount">{{ item.amount }}</span>
                    </li>
                </ul>
            </section>
        </template>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import type { StatementCheckLine, StatementCheckEntry, StatementCheckResponse } from '@/models/finance_bills.ts';

interface GroupItem {
    date: string;
    description: string;
    amount: string;
    installment: string;
}

const props = defineProps<{
    accountId: string;
    currency: string;
    year: number;
    month: number;
}>();

const emit = defineEmits<{
    (e: 'error', error: unknown): void;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const file = ref<File | null>(null);
const checking = ref<boolean>(false);
const result = ref<StatementCheckResponse | null>(null);

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), props.currency);
}

function fromLine(line: StatementCheckLine): GroupItem {
    return {
        date: line.date,
        description: line.description,
        amount: formatCents(line.amount),
        installment: line.installmentTotal > 0 ? `${line.installmentNo}/${line.installmentTotal}` : ''
    };
}

function fromEntry(entry: StatementCheckEntry): GroupItem {
    return { date: entry.date, description: entry.description || '-', amount: formatCents(entry.amount), installment: '' };
}

const groups = computed(() => {
    const r = result.value;

    if (!r) {
        return [];
    }

    return [
        { key: 'missing', title: tt('On the statement, not in the app'), items: r.missingInApp.map(fromLine) },
        { key: 'extra', title: tt('In the app, not on the statement'), items: r.extraInApp.map(fromEntry) },
        {
            key: 'mismatch',
            title: tt('Different amount'),
            items: r.amountMismatch.map(m => ({
                ...fromLine(m.line),
                amount: `${formatCents(m.line.amount)} / ${formatCents(m.entry.amount)}`
            }))
        },
        { key: 'matched', title: tt('Matched'), items: r.matched.map(m => fromLine(m.line)) }
    ];
});

watch(() => [props.accountId, props.year, props.month], () => {
    result.value = null;
});

function onFileChange(event: Event): void {
    const input = event.target as HTMLInputElement;
    file.value = input.files && input.files[0] ? input.files[0] : null;
    result.value = null;
}

function runCheck(): void {
    if (!file.value || checking.value) {
        return;
    }

    checking.value = true;

    services.checkFinanceCardStatementPdf({
        accountId: props.accountId,
        year: props.year,
        month: props.month,
        file: file.value
    }).then(response => {
        checking.value = false;

        if (response.data && response.data.success && response.data.result) {
            result.value = response.data.result;
        } else {
            emit('error', new Error('Unable to check the statement'));
        }
    }).catch(error => {
        checking.value = false;
        emit('error', error);
    });
}
</script>

<style>
.statement-check {
    display: flex;
    flex-direction: column;
    gap: 12px;
}

.statement-check__hint,
.statement-check__empty {
    margin: 0;
    font-size: 0.875rem;
    opacity: 0.7;
}

.statement-check__file {
    display: block;
    padding: 12px;
    border: 1px dashed currentcolor;
    border-radius: 12px;
    cursor: pointer;
    overflow-wrap: anywhere;
}

.statement-check__file input {
    display: none;
}

.statement-check__run {
    align-self: flex-start;
    padding: 8px 16px;
    border-radius: 999px;
    border: 0;
    background: rgb(var(--v-theme-primary, 0 0 0));
    color: rgb(var(--v-theme-on-primary, 255 255 255));
    cursor: pointer;
}

.statement-check__run:disabled {
    opacity: 0.5;
    cursor: default;
}

.statement-check__totals {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
}

.statement-check__totals > div {
    display: flex;
    flex-direction: column;
    font-size: 0.8125rem;
}

.statement-check__totals strong {
    font-size: 1rem;
}

.statement-check__bad {
    color: rgb(var(--v-theme-error, 200 0 0));
}

.statement-check__group h4 {
    margin: 0 0 4px;
}

.statement-check__group ul {
    list-style: none;
    margin: 0;
    padding: 0;
}

.statement-check__group li {
    display: grid;
    grid-template-columns: 5.5rem 1fr auto;
    gap: 8px;
    padding: 4px 0;
    font-size: 0.875rem;
}

.statement-check__amount {
    text-align: end;
    white-space: nowrap;
}
</style>
