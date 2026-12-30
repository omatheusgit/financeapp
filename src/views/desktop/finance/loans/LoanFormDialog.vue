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
                            <amount-input :label="tt('loan.principal')" :currency="ui.defaultCurrency.value" :show-currency="true" :disabled="principalLocked"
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
                            <amount-input :label="tt('loan.comesBack')" :currency="ui.defaultCurrency.value" :show-currency="true" :disabled="writtenOff"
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
import { useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';
import { useLoanUi } from './ui.ts';
import { useCentsModel } from '../save/ui.ts';
import { useLoanForm } from '@/views/base/finance/loans/loanForm.ts';

import { LOAN_MAX_COUNT } from '@/lib/finance/loans.ts';
import type { UnlinkedExpense } from '@/models/finance_loans.ts';

const props = defineProps<{ unlinked: UnlinkedExpense[] }>();
const emit = defineEmits<{ changed: [] }>();

const confirmDialog = useTemplateRef<InstanceType<typeof ConfirmDialog>>('confirmDialog');
const ui = useLoanUi(confirmDialog);
const { tt } = ui;
const {
    opened, submitting, editing, kind, person, description, source, accountId, entryId, principalText, interestMode,
    rateText, comesBackText, countText, dueDayText, firstMonth, accounts, writtenOff, principalLocked, dueDay,
    sourceOptions, interestOptions, entryOptions, preview, canSubmit, open, selectEntry, submit, remove
} = useLoanForm(ui, props, emit);
const principal = useCentsModel(principalText);
const comesBack = useCentsModel(comesBackText);

defineExpose({ open });
</script>

<style>
.fiado-preview {
    font-weight: 700;
}
</style>
