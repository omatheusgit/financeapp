<template>
    <v-list class="holding-list" lines="two">
        <template :key="holding.accountId" v-for="(holding, index) in holdings">
            <v-divider v-if="index > 0" />
            <v-list-item class="holding-row px-1 py-2" @click="emit('select', holding)">
                <template #prepend>
                    <span class="holding-mark me-3" :style="{ background: `#${getInvestmentType(holding.type).color}` }"></span>
                </template>
                <v-list-item-title class="text-wrap font-weight-bold">{{ holding.name }}</v-list-item-title>
                <v-list-item-subtitle class="holding-about text-wrap">{{ describe(holding) }}</v-list-item-subtitle>
                <v-list-item-subtitle class="holding-about holding-quotas text-wrap" v-if="holding.quantityMicro">{{ describeQuantity(holding) }}</v-list-item-subtitle>
                <template #append>
                    <div class="d-flex flex-column align-end ms-3">
                        <strong class="text-no-wrap">{{ formatCents(holding.value, holding.currency) }}</strong>
                        <span class="text-caption text-no-wrap" :class="holding.result < 0 ? 'text-error' : 'text-medium-emphasis'">{{ formatResult(holding.result, holding.currency) }}</span>
                        <span class="text-caption text-medium-emphasis text-no-wrap">{{ tt(isAvailable(holding) ? 'investments.available' : 'investments.locked') }}</span>
                    </div>
                </template>
            </v-list-item>
        </template>
    </v-list>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { getInvestmentType } from '@/lib/finance/investments.ts';

defineProps<{
    holdings: InvestmentResponse[];
    describe: (holding: InvestmentResponse) => string;
    describeQuantity: (holding: InvestmentResponse) => string;
    formatCents: (cents: number, currency?: string) => string;
    formatResult: (cents: number, currency: string) => string;
    isAvailable: (holding: InvestmentResponse) => boolean;
}>();
const emit = defineEmits<{ select: [holding: InvestmentResponse] }>();

const { tt } = useI18n();
</script>

<style>
.holding-mark {
    display: block;
    width: 10px;
    height: 40px;
    border-radius: 6px;
}

.holding-row .holding-about {
    display: block;
    -webkit-line-clamp: unset;
}
</style>
