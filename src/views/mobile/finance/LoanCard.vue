<template>
    <div class="card save-card fiado-card">
        <div class="card-content card-content-padding">
            <div class="save-head">
                <span class="ebk-tone-badge" :class="loan.kind === 'loan' ? `ebk-tone--${getAccountTone()}` : 'ebk-tone--primary'">
                    <f7-icon :f7="loan.kind === 'loan' ? 'money_dollar_circle_fill' : 'bag_fill'"></f7-icon>
                </span>
                <div class="save-head-text">
                    <div class="save-name">{{ name }}</div>
                    <div class="text-color-gray">{{ kind }}</div>
                </div>
                <FinanceAssistant character="piggy" :size="56" :mood="loan.state === 'late' ? 'attention' : 'normal'" />
                <f7-button role="button" tonal round class="save-add" icon-f7="plus" :aria-label="tt('format.misc.loanReceiveFrom', { name })"
                           @click="emit('receive')" v-if="!closed"></f7-button>
            </div>

            <div class="fiado-state" :class="`fiado-state-${chip.tone}`">{{ chip.text }}</div>
            <div class="save-values fiado-values">
                <span class="save-value">{{ formatCents(loan.totalAmount) }}</span>
                <span class="text-color-gray">{{ tt('loan.totalValue') }}</span>
            </div>
            <div class="text-color-gray">{{ terms }}</div>
            <f7-progressbar class="save-bar ebk-tone-bar--primary" :aria-label="tt('loan.progress')" :progress="progress" />
            <div class="text-color-gray">
                {{ tt('format.misc.loanReceived', { received: formatCents(loan.receivedAmount), remaining: formatCents(loan.remainingAmount) }) }}
            </div>
            <div class="finance-text-over" v-if="loan.state === 'written_off'">
                {{ tt('format.misc.loanWrittenOff', { amount: formatCents(loan.writtenOffAmount) }) }}
            </div>
            <button type="button" class="save-place" @click="emit('receive')" v-if="showNext">
                <strong>{{ nextText }}</strong>
                <f7-icon f7="chevron_right"></f7-icon>
            </button>
            <button type="button" class="save-place save-place-pending" @click="emit('edit')" v-if="loan.incomplete && !closed">
                {{ tt('loan.incomplete') }}
            </button>

            <f7-button role="button" fill round large class="save-main" @click="emit('receive')" v-if="!closed">{{ tt('loan.received') }}</f7-button>
            <div class="save-actions">
                <f7-button role="button" tonal round @click="emit('charge')" v-if="!closed">{{ tt('loan.charge') }}</f7-button>
                <f7-button role="button" tonal round @click="emit('interest')" v-if="!closed">{{ tt('loan.moreInterest') }}</f7-button>
                <f7-button role="button" tonal round @click="emit('history')">{{ tt('save.history') }}</f7-button>
                <f7-button role="button" tonal round @click="emit('edit')">{{ tt('Edit') }}</f7-button>
                <f7-button role="button" tonal round color="red" @click="emit('writeOff')" v-if="!closed">{{ tt('loan.writeOff') }}</f7-button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { useMobileLoanUi } from './financePageHelpers.ts';
import { useLoanCard } from '@/views/base/finance/loans/loanCard.ts';

import { getAccountTone } from '@/lib/tone.ts';
import type { Loan } from '@/models/finance_loans.ts';

const props = defineProps<{ loan: Loan }>();
const emit = defineEmits<{ receive: [], charge: [], interest: [], history: [], edit: [], writeOff: [] }>();

const ui = useMobileLoanUi();
const { tt, formatCents } = ui;
const { closed, name, kind, chip, terms, progress, showNext, nextText } = useLoanCard(ui, props);
</script>

<style>
.fiado-state {
    display: inline-block;
    margin-top: 10px;
    padding: 2px 10px;
    border-radius: 999px;
    font-size: 13px;
    font-weight: 600;
    background: rgba(128, 128, 128, 0.12);
}

.fiado-state-primary {
    color: var(--f7-theme-color);
}

.fiado-state-error {
    color: #c62a2f;
}

.fiado-state-warning {
    color: #a16207;
}

.dark .fiado-state-error {
    color: var(--ebk-dark-expense);
}

.dark .fiado-state-warning {
    color: var(--ebk-dark-amber);
}

.fiado-values {
    justify-content: flex-start;
    margin-top: 4px;
}
</style>
