<template>
    <v-dialog width="640" scrollable v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ editing ? tt('loan.edit') : tt('loan.new') }}</template>
            <v-card-text>
                <v-form @submit.prevent="submit">
                    <v-row>
                        <v-col cols="12" v-if="!editing">
                            <v-chip-group mandatory selected-class="text-primary" v-model="kind">
                                <v-chip filter value="loan">{{ tt('loan.lent') }}</v-chip>
                                <v-chip filter value="sale">{{ tt('loan.sold') }}</v-chip>
                            </v-chip-group>
                            <div class="text-caption text-medium-emphasis mb-2">{{ tt(kind === 'loan' ? 'loan.lentHint' : 'loan.soldHint') }}</div>
                        </v-col>
                        <v-col cols="12" sm="5">
                            <v-text-field autofocus :label="tt('loan.person')" maxlength="64" v-model="person" />
                        </v-col>
                        <v-col cols="12" sm="7">
                            <v-text-field :label="tt('Description')" maxlength="200" v-model="description" />
                        </v-col>
                        <v-col cols="12" v-if="!editing && kind === 'loan'">
                            <v-select :label="tt('loan.from')" item-title="title" item-value="value" :items="sourceOptions" v-model="source" />
                        </v-col>
                        <v-col cols="12" v-if="!editing && kind === 'loan' && source === 'account'">
                            <v-select :label="tt('Account')" item-title="name" item-value="id" :no-data-text="tt('No accounts available')"
                                      :items="accounts" v-model="accountId" />
                        </v-col>
                        <v-col cols="12" v-if="!editing && kind === 'loan' && source === 'entry'">
                            <v-select :label="tt('loan.expense')" item-title="title" item-value="value" :items="entryOptions"
                                      :no-data-text="tt('loan.noExpense')" :model-value="entryId" @update:model-value="selectEntry($event)" />
                            <div class="text-caption text-medium-emphasis mb-2">{{ tt('loan.expenseHint') }}</div>
                        </v-col>
                        <v-col cols="12" sm="6">
                            <amount-input :label="tt('loan.principal')" :currency="currency" :show-currency="true" :disabled="principalLocked"
                                          :persistent-placeholder="true" v-model="principal" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field type="number" min="1" :max="LOAN_MAX_COUNT" :label="tt('loan.installments')" :disabled="writtenOff" v-model="countText" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-select :label="tt('loan.interest')" item-title="title" item-value="value" :items="interestOptions" :disabled="writtenOff" v-model="interestMode" />
                        </v-col>
                        <v-col cols="12" sm="6" v-if="interestMode === 'monthly' || interestMode === 'yearly'">
                            <v-text-field inputmode="decimal" :label="tt('loan.rate')" suffix="%" :disabled="writtenOff" v-model="rateText" />
                        </v-col>
                        <v-col cols="12" sm="6" v-if="interestMode === 'total'">
                            <amount-input :label="tt('loan.comesBack')" :currency="currency" :show-currency="true" :disabled="writtenOff"
                                          :persistent-placeholder="true" v-model="comesBack" />
                        </v-col>
                        <v-col cols="12" sm="6">
                            <v-text-field type="number" min="1" max="31" :label="tt('loan.dueDay')" :disabled="writtenOff" v-model="dueDayText" />
                        </v-col>
                        <v-col cols="12" sm="6" v-if="dueDay > 0">
                            <v-text-field type="month" :label="tt('loan.firstMonth')" :disabled="writtenOff" v-model="firstMonth" />
                        </v-col>
                        <v-col cols="12" v-if="preview">
                            <div class="fiado-preview text-primary" aria-live="polite">{{ preview }}</div>
                        </v-col>
                    </v-row>
                </v-form>
            </v-card-text>
            <v-card-actions>
                <v-btn color="error" variant="text" :disabled="submitting" @click="remove" v-if="editing">{{ tt('loan.delete') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
    <confirm-dialog ref="confirmDialog" />
</template>

<script setup lang="ts">
import { computed, ref, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import { useLoanUi } from './ui.ts';

import { LOAN_MAX_COUNT, formatRateBp, getInstallmentAmount, getLoanInterest, getNextMonth, getUnlinkedValue, parseMonth, parseRateToBp } from '@/lib/finance/loans.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import type { Loan, LoanInterestMode, LoanKind, LoanTerms, UnlinkedExpense } from '@/models/finance_loans.ts';

const props = defineProps<{ unlinked: UnlinkedExpense[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useLoanUi();
const { tt, formatCents, formatDate } = ui;

const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const opened = ref<boolean>(false);
const submitting = ref<boolean>(false);
const editing = ref<Loan | null>(null);
const kind = ref<LoanKind>('loan');
const person = ref<string>('');
const description = ref<string>('');
const source = ref<'account' | 'entry' | 'none'>('account');
const accountId = ref<string | null>(null);
const entryId = ref<string | null>(null);
const principal = ref<number>(0);
const interestMode = ref<LoanInterestMode>('none');
const rateText = ref<string>('');
const comesBack = ref<number>(0);
const countText = ref<string>('1');
const dueDayText = ref<string>('');
const firstMonth = ref<string>('');
const plans = ref<{ id: string, totalAmount: number }[]>([]);
let requestKey = '';

const currency = computed<string>(() => ui.defaultCurrency.value);
const accounts = computed(() => ui.getAccounts(false));
const writtenOff = computed<boolean>(() => editing.value?.status === 'written_off');
// the ledger already holds the value, or payments were split on it
const principalLocked = computed<boolean>(() => !!editing.value && (writtenOff.value
    || editing.value.sourceTransactionId !== '0' || editing.value.sourcePlanId !== '0' || editing.value.receivedAmount > 0));
const count = computed<number>(() => Number(countText.value || '1'));
const dueDay = computed<number>(() => Number(dueDayText.value || '0'));
const rateBp = computed<number | undefined>(() => parseRateToBp(rateText.value || '0'));
const sourceOptions = computed(() => [
    { value: 'account', title: tt('loan.fromAccount') },
    { value: 'entry', title: tt('loan.fromEntry') },
    { value: 'none', title: tt('loan.fromNowhere') }
]);
const interestOptions = computed(() => [
    { value: 'none', title: tt('loan.noInterest') },
    { value: 'monthly', title: tt('loan.monthly') },
    { value: 'yearly', title: tt('loan.yearly') },
    { value: 'total', title: tt('loan.comesBack') }
]);
const entryOptions = computed(() => props.unlinked.map(entry => ({
    value: entry.transactionId,
    title: [formatDate(entry.time), entry.comment || tt('loan.expense'), formatCents(entry.amount)].join(' · ')
})));

const validTerms = computed<boolean>(() => Number.isInteger(count.value) && count.value >= 1 && count.value <= LOAN_MAX_COUNT
    && Number.isInteger(dueDay.value) && dueDay.value >= 0 && dueDay.value <= 31
    && (dueDay.value === 0 || !!parseMonth(firstMonth.value))
    && ((interestMode.value !== 'monthly' && interestMode.value !== 'yearly') || rateBp.value !== undefined)
    && (interestMode.value !== 'total' || comesBack.value >= principal.value));
const interest = computed<number>(() => getLoanInterest(interestMode.value, principal.value, rateBp.value ?? 0, comesBack.value, count.value));
const total = computed<number>(() => principal.value + interest.value + (editing.value?.extraInterestAmount ?? 0));
const preview = computed<string>(() => {
    if (principal.value <= 0 || !validTerms.value) {
        return '';
    }

    return tt('format.misc.loanPreview', {
        total: formatCents(total.value),
        interest: formatCents(total.value - principal.value),
        count: count.value,
        amount: formatCents(getInstallmentAmount(total.value, count.value))
    });
});
const canSubmit = computed<boolean>(() => !submitting.value && principal.value > 0 && validTerms.value
    && (!!editing.value || kind.value === 'sale'
        || source.value === 'none' || (source.value === 'account' ? !!accountId.value : !!entryId.value)));

function reset(loan: Loan | null): void {
    editing.value = loan;
    kind.value = loan?.kind ?? 'loan';
    person.value = loan?.person ?? '';
    description.value = loan?.description ?? '';
    source.value = 'account';
    accountId.value = accounts.value[0]?.id ?? null;
    entryId.value = null;
    principal.value = loan?.principalAmount ?? 0;
    interestMode.value = loan?.interestMode ?? 'none';
    rateText.value = formatRateBp(loan?.interestRateBp ?? 0);
    comesBack.value = loan?.interestMode === 'total' ? loan.principalAmount + loan.interestAmount : 0;
    countText.value = String(loan?.count ?? 1);
    dueDayText.value = loan?.dueDay ? String(loan.dueDay) : '';
    firstMonth.value = loan?.dueDay ? `${loan.firstDueYear}-${String(loan.firstDueMonth).padStart(2, '0')}` : getNextMonth(new Date());
    requestKey = generateRandomUUID();
    opened.value = true;
}

// entry: the expense to turn into a loan
function open(loan?: Loan, entry?: UnlinkedExpense): void {
    reset(loan ?? null);

    services.getAllInstallmentPlans().then(response => {
        plans.value = response.data?.result ?? [];

        if (entry && entryId.value === entry.transactionId) {
            principal.value = getUnlinkedValue(entry, plans.value);
        }
    }).catch(() => {
        plans.value = [];
    });

    if (entry) {
        source.value = 'entry';
        selectEntry(entry.transactionId);
    }
}

function selectEntry(id: string | null): void {
    entryId.value = id;
    const entry = props.unlinked.find(item => item.transactionId === id);

    if (entry) {
        principal.value = getUnlinkedValue(entry, plans.value);
        description.value ||= entry.comment.slice(0, 200);
    }
}

function getTerms(): LoanTerms {
    const month = dueDay.value > 0 ? parseMonth(firstMonth.value) : undefined;

    return {
        person: person.value.trim(),
        description: description.value.trim(),
        interestMode: interestMode.value,
        interestRateBp: rateBp.value ?? 0,
        totalAmount: interestMode.value === 'total' ? comesBack.value : 0,
        count: count.value,
        dueDay: dueDay.value,
        firstDueYear: month?.year ?? 0,
        firstDueMonth: month?.month ?? 0
    };
}

function done(): void {
    opened.value = false;
    ui.invalidateLedger();
    emit('changed');
}

function submit(): void {
    if (!canSubmit.value) {
        return;
    }

    const fromAccount = kind.value === 'loan' && source.value === 'account';
    const fromEntry = kind.value === 'loan' && source.value === 'entry';
    const request = editing.value
        ? services.modifyLoan({ ...getTerms(), id: editing.value.id, principalAmount: principalLocked.value ? 0 : principal.value })
        : services.addLoan({
            ...getTerms(),
            kind: kind.value,
            principalAmount: principal.value,
            sourceAccountId: fromAccount ? accountId.value ?? undefined : undefined,
            sourceTransactionId: fromEntry ? entryId.value ?? undefined : undefined
        }, requestKey);

    submitting.value = true;
    request.then(done).catch(error => {
        ui.handleError(error, 'Unable to save the loan');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(): void {
    const loan = editing.value;

    if (!loan) {
        return;
    }

    confirmDialog.value?.open(tt('loan.deleteConfirm')).then(() => {
        submitting.value = true;
        services.deleteLoan(loan.id).then(done).catch(error => {
            ui.handleError(error, 'Unable to save the loan');
        }).finally(() => {
            submitting.value = false;
        });
    });
}

defineExpose({ open });
</script>

<style>
.fiado-preview {
    font-weight: 700;
}
</style>
