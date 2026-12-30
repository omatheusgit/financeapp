<template>
    <v-card class="h-100 d-flex flex-column save-card fiado-card">
        <v-card-item>
            <template #prepend>
                <span class="ebk-tone-badge ebk-tone-badge--sm" :class="loan.kind === 'loan' ? `ebk-tone--${getAccountTone()}` : 'ebk-tone--primary'">
                    <v-icon :icon="loan.kind === 'loan' ? mdiHandCoin : mdiStorefront" />
                </span>
            </template>
            <v-card-title class="text-wrap">{{ name }}</v-card-title>
            <v-card-subtitle class="text-wrap">{{ kind }}</v-card-subtitle>
            <template #append>
                <FinanceAssistant character="piggy" :size="56" :mood="loan.state === 'late' ? 'attention' : 'normal'" />
                <v-btn class="ms-1" density="comfortable" color="primary" variant="tonal" :icon="true"
                       :aria-label="tt('format.misc.loanReceiveFrom', { name })" @click="emit('receive')" v-if="!closed">
                    <v-icon :icon="mdiPlus" size="22" />
                </v-btn>
            </template>
        </v-card-item>

        <v-card-text class="flex-grow-1">
            <v-chip size="small" class="mb-2" :color="chip.tone">{{ chip.text }}</v-chip>
            <div class="d-flex align-baseline flex-wrap ga-2">
                <span class="save-value">{{ formatCents(loan.totalAmount) }}</span>
                <span class="text-caption text-medium-emphasis">{{ tt('loan.totalValue') }}</span>
            </div>
            <div class="text-medium-emphasis">{{ terms }}</div>
            <v-progress-linear height="6" rounded class="ebk-bar my-2" color="primary"
                               :aria-label="tt('loan.progress')" :model-value="progress" />
            <div class="text-medium-emphasis">
                {{ tt('format.misc.loanReceived', { received: formatCents(loan.receivedAmount), remaining: formatCents(loan.remainingAmount) }) }}
            </div>
            <div class="text-error mt-1" v-if="loan.state === 'written_off'">
                {{ tt('format.misc.loanWrittenOff', { amount: formatCents(loan.writtenOffAmount) }) }}
            </div>
            <v-btn block class="fiado-next mt-3 justify-space-between" variant="tonal" color="primary" height="auto"
                   :append-icon="mdiChevronRight" @click="emit('receive')" v-if="showNext">
                <span class="text-start py-2">{{ nextText }}</span>
            </v-btn>
            <button type="button" class="fiado-incomplete d-block w-100 text-start mt-3 pa-3" @click="emit('edit')" v-if="loan.incomplete && !closed">
                {{ tt('loan.incomplete') }}
            </button>
        </v-card-text>

        <v-card-actions class="px-4 pb-4 flex-wrap ga-2">
            <v-btn block class="ms-0" color="primary" variant="flat" rounded="pill" :prepend-icon="mdiCashPlus"
                   @click="emit('receive')" v-if="!closed">{{ tt('loan.received') }}</v-btn>
            <v-btn class="ms-0" color="primary" variant="tonal" rounded="pill" @click="emit('charge')" v-if="!closed">{{ tt('loan.charge') }}</v-btn>
            <v-btn class="ms-0" color="primary" variant="tonal" rounded="pill" @click="emit('interest')" v-if="!closed">{{ tt('loan.moreInterest') }}</v-btn>
            <v-btn class="ms-0" color="primary" variant="tonal" rounded="pill" @click="emit('history')">{{ tt('save.history') }}</v-btn>
            <v-btn class="ms-0" color="primary" variant="tonal" rounded="pill" @click="emit('edit')">{{ tt('Edit') }}</v-btn>
            <v-btn class="ms-0" color="error" variant="tonal" rounded="pill" @click="emit('writeOff')" v-if="!closed">{{ tt('loan.writeOff') }}</v-btn>
        </v-card-actions>
    </v-card>
</template>

<script setup lang="ts">
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { useLoanUi } from './ui.ts';
import { useLoanCard } from '@/views/base/finance/loans/loanCard.ts';

import { getAccountTone } from '@/lib/tone.ts';
import type { Loan } from '@/models/finance_loans.ts';

import { mdiPlus, mdiCashPlus, mdiChevronRight, mdiHandCoin, mdiStorefront } from '@mdi/js';

const props = defineProps<{ loan: Loan }>();
const emit = defineEmits<{ receive: [], charge: [], interest: [], history: [], edit: [], writeOff: [] }>();

const ui = useLoanUi();
const { tt, formatCents } = ui;
const { closed, name, kind, chip, terms, progress, showNext, nextText } = useLoanCard(ui, props);
</script>

<style>
.fiado-card .fiado-next .v-btn__content {
    flex: 1;
    justify-content: start;
    white-space: normal;
    text-align: start;
}

.fiado-incomplete {
    border: 1px dashed rgba(var(--ebk-border), 0.4);
    border-radius: 12px;
    cursor: pointer;
}
</style>
