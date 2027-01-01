<template>
    <v-dialog width="560" :model-value="!!holding" @update:model-value="holding = null">
        <v-card class="pa-2" v-if="holding">
            <template #title><span class="text-wrap">{{ holding.name }}</span></template>
            <template #subtitle><span class="text-wrap">{{ describe(holding) }}</span></template>
            <template #append>
                <ExplainTip no-tour :key="holding.type" :title="tt(getInvestmentType(holding.type).name)" :text="tt(getInvestmentType(holding.type).tip)" />
            </template>
            <v-card-text>
                <div class="d-flex align-baseline flex-wrap ga-2">
                    <span class="investment-total">{{ ui.formatCents(holding.value, holding.currency) }}</span>
                    <span class="text-medium-emphasis">{{ tt(isAvailable(holding) ? 'investments.available' : 'investments.locked') }}</span>
                </div>
                <div class="d-flex flex-wrap ga-3 mt-3">
                    <v-sheet class="investment-stat">
                        <div class="text-caption text-medium-emphasis">{{ tt('investments.invested') }}</div>
                        <div class="investment-figure">{{ ui.formatCents(holding.invested, holding.currency) }}</div>
                    </v-sheet>
                    <v-sheet class="investment-stat">
                        <div class="text-caption text-medium-emphasis">{{ tt('investments.result') }}</div>
                        <div class="investment-figure" :class="{ 'text-error': holding.result < 0 }">{{ formatResult(holding.result, holding.currency) }}</div>
                    </v-sheet>
                </div>
                <div class="d-flex flex-wrap ga-3 mt-3 investment-quotas" v-if="holding.quantityMicro">
                    <v-sheet class="investment-stat">
                        <div class="text-caption text-medium-emphasis">{{ tt('investments.quotas') }}</div>
                        <div class="investment-figure">{{ formatQuantityMicro(holding.quantityMicro) }}</div>
                    </v-sheet>
                    <v-sheet class="investment-stat">
                        <div class="text-caption text-medium-emphasis">{{ tt('investments.quotaPrice') }}</div>
                        <div class="investment-figure">{{ holding.averagePrice ? ui.formatCents(holding.averagePrice, holding.currency) : '-' }}</div>
                    </v-sheet>
                </div>
                <div class="text-medium-emphasis mt-3" v-else-if="getInvestmentType(holding.type).quantity && (holding.value || holding.invested)">
                    {{ tt('investments.unknownQuantity') }}
                </div>
                <div class="text-medium-emphasis mt-3">{{ tt('investments.checkedOn', { date: ui.formatDate(holding.valueUnixTime) }) }}</div>
                <div class="text-caption text-medium-emphasis mt-1" v-if="!holding.investedKnown">
                    {{ tt('investments.countedFrom', { date: ui.formatDate(holding.createdUnixTime) }) }}
                </div>

                <div class="d-flex flex-wrap ga-2 mt-4">
                    <v-btn color="primary" variant="flat" rounded="pill" @click="act('deposit')">{{ tt('investments.deposit') }}</v-btn>
                    <v-btn color="primary" variant="tonal" rounded="pill" :disabled="!canRedeem(holding)" @click="act('redeem')">{{ tt('investments.redeem') }}</v-btn>
                    <v-btn color="primary" variant="tonal" rounded="pill" @click="act('value')">{{ tt('investments.confirmValue') }}</v-btn>
                    <v-btn color="primary" variant="tonal" rounded="pill" @click="leave(target => emit('dividend', target))">{{ tt('investments.dividends.fromHolding') }}</v-btn>
                </div>
            </v-card-text>
            <v-card-actions>
                <v-btn color="error" variant="text" @click="leave(target => emit('remove', target))">{{ tt('Delete') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" @click="leave(target => emit('edit', target))">{{ tt('Edit') }}</v-btn>
                <v-btn variant="text" @click="holding = null">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { ref } from 'vue';

import type { InvestmentMoneyKind } from '@/views/base/finance/investments/money.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { canRedeem, formatQuantityMicro, getInvestmentType } from '@/lib/finance/investments.ts';

defineProps<{
    describe: (holding: InvestmentResponse) => string;
    formatResult: (cents: number, currency: string) => string;
    isAvailable: (holding: InvestmentResponse) => boolean;
}>();
const emit = defineEmits<{
    money: [kind: InvestmentMoneyKind, holding: InvestmentResponse];
    dividend: [holding: InvestmentResponse];
    edit: [holding: InvestmentResponse];
    remove: [holding: InvestmentResponse];
}>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const holding = ref<InvestmentResponse | null>(null);

// Each action has its own dialog; this one gives way to it.
function leave(next: (target: InvestmentResponse) => void): void {
    const target = holding.value;
    holding.value = null;

    if (target) {
        next(target);
    }
}

function act(kind: InvestmentMoneyKind): void {
    leave(target => emit('money', kind, target));
}

function open(value: InvestmentResponse): void {
    holding.value = value;
}

defineExpose({ open });
</script>
