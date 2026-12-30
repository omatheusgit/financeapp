<template>
    <f7-popup class="loan-form" push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                <f7-nav-title :title="editing ? tt('loan.edit') : tt('loan.new')"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>

            <template v-if="!editing">
                <f7-block class="margin-bottom-half">
                    <f7-segmented strong>
                        <f7-button class="fiado-tab" role="button" :aria-pressed="kind === 'loan'" :active="kind === 'loan'" @click="kind = 'loan'">{{ tt('loan.lent') }}</f7-button>
                        <f7-button class="fiado-tab" role="button" :aria-pressed="kind === 'sale'" :active="kind === 'sale'" @click="kind = 'sale'">{{ tt('loan.sold') }}</f7-button>
                    </f7-segmented>
                </f7-block>
                <f7-block class="text-color-gray margin-top-half">{{ tt(kind === 'loan' ? 'loan.lentHint' : 'loan.soldHint') }}</f7-block>
            </template>

            <f7-list strong inset dividers>
                <f7-list-input type="text" :label="tt('loan.person')" maxlength="64" :value="person" @input="person = $event.target.value" />
                <f7-list-input type="text" :label="tt('Description')" maxlength="200" :value="description" @input="description = $event.target.value" />
                <template v-if="!editing && kind === 'loan'">
                    <f7-list-input type="select" :label="tt('loan.from')" :value="source" @change="source = $event.target.value">
                        <option :key="option.value" :value="option.value" v-for="option in sourceOptions">{{ option.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('Account')" :value="accountId ?? ''" @change="accountId = $event.target.value || null" v-if="source === 'account'">
                        <option value="">{{ accounts.length ? '-' : tt('No accounts available') }}</option>
                        <option :key="account.id" :value="account.id" v-for="account in accounts">{{ account.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="select" :label="tt('loan.expense')" :info="tt('loan.expenseHint')"
                                   :value="entryId ?? ''" @change="selectEntry($event.target.value || null)" v-if="source === 'entry'">
                        <option value="">{{ entryOptions.length ? '-' : tt('loan.noExpense') }}</option>
                        <option :key="option.value" :value="option.value" v-for="option in entryOptions">{{ option.title }}</option>
                    </f7-list-input>
                </template>
                <f7-list-input type="text" inputmode="decimal" :label="tt('loan.principal')" placeholder="0,00" :disabled="principalLocked"
                               :value="principalText" @input="principalText = $event.target.value" />
                <f7-list-input type="number" inputmode="numeric" min="1" :max="LOAN_MAX_COUNT" :label="tt('loan.installments')" :disabled="writtenOff"
                               :value="countText" @input="countText = $event.target.value" />
                <f7-list-input type="select" :label="tt('loan.interest')" :disabled="writtenOff" :value="interestMode" @change="interestMode = $event.target.value">
                    <option :key="option.value" :value="option.value" v-for="option in interestOptions">{{ option.title }}</option>
                </f7-list-input>
                <f7-list-input type="text" inputmode="decimal" :label="`${tt('loan.rate')} (%)`" placeholder="0" :disabled="writtenOff"
                               :value="rateText" @input="rateText = $event.target.value" v-if="interestMode === 'monthly' || interestMode === 'yearly'" />
                <f7-list-input type="text" inputmode="decimal" :label="tt('loan.comesBack')" placeholder="0,00" :disabled="writtenOff"
                               :value="comesBackText" @input="comesBackText = $event.target.value" v-if="interestMode === 'total'" />
                <f7-list-input type="number" inputmode="numeric" min="1" max="31" :label="tt('loan.dueDay')" :disabled="writtenOff"
                               :value="dueDayText" @input="dueDayText = $event.target.value" />
                <f7-list-input type="month" :label="tt('loan.firstMonth')" :disabled="writtenOff"
                               :value="firstMonth" @input="firstMonth = $event.target.value" v-if="dueDay > 0" />
            </f7-list>

            <f7-block class="loan-preview" aria-live="polite" v-if="preview">{{ preview }}</f7-block>

            <f7-block v-if="editing">
                <f7-button role="button" large tonal color="red" :class="{ disabled: submitting }" :text="tt('loan.delete')" @click="remove"></f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanForm } from '@/views/base/finance/loans/loanForm.ts';

import { LOAN_MAX_COUNT } from '@/lib/finance/loans.ts';
import type { UnlinkedExpense } from '@/models/finance_loans.ts';

const props = defineProps<{ unlinked: UnlinkedExpense[] }>();
const emit = defineEmits<{ changed: [] }>();

const ui = useMobileLoanUi();
const { tt } = ui;
const {
    opened, submitting, editing, kind, person, description, source, accountId, entryId, principalText, interestMode,
    rateText, comesBackText, countText, dueDayText, firstMonth, accounts, writtenOff, principalLocked, dueDay,
    sourceOptions, interestOptions, entryOptions, preview, canSubmit, open, selectEntry, submit, remove
} = useLoanForm(ui, props, emit);

defineExpose({ open });
</script>

<style>
.loan-preview {
    font-weight: 700;
    color: var(--f7-theme-color);
}
</style>
