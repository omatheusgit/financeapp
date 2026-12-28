<template>
    <!-- What a savings box says about its money, on its card and on the card of the goal that owns it. -->
    <div class="save-jar-info">
        <div v-if="box.pendingYield">{{ box.taxKind === 'exempt' ? tt('savingsEstimate') : tt('savingsEstimateBeforeTax') }}</div>
        <div>{{ yieldLabel(box) }}</div>
        <div>{{ tt('Deposited') }} {{ formatCents(box.principal, box.currency) }} · {{ tt('Earned') }} {{ formatCents(box.expected - box.principal, box.currency) }}</div>
        <template v-if="box.expected > 0">
            <div v-if="box.withdrawal.iof">{{ tt('IOF (estimated)') }} {{ formatCents(-box.withdrawal.iof, box.currency) }}</div>
            <div v-if="box.withdrawal.ir">{{ tt('Income tax (estimated)') }} {{ formatCents(-box.withdrawal.ir, box.currency) }}</div>
            <div v-if="box.withdrawal.uncredited">{{ tt('Yield not paid before the anniversary') }} {{ formatCents(-box.withdrawal.uncredited, box.currency) }}</div>
            <div v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.locked">{{ tt('Still locked') }} {{ formatCents(-box.withdrawal.locked, box.currency) }}</div>
            <div class="savings-box-withdrawal">
                <strong>{{ box.withdrawal.rule === 'unknown' ? tt('Estimated after taxes') : tt('You can withdraw today') }}
                    {{ formatCents(box.withdrawal.rule === 'unknown' ? box.withdrawal.net : box.withdrawal.available, box.currency) }}</strong>
                <explain-tip :title="tt('When can I withdraw?')" :text="getWithdrawalHelp(box, tt, formatIsoDate)" />
            </div>
            <div v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.nextUnlockDate">
                {{ tt('format.misc.savingsNextUnlock', { amount: formatCents(box.withdrawal.nextUnlockAmount, box.currency), date: formatIsoDate(box.withdrawal.nextUnlockDate) }) }}
            </div>
            <template v-if="box.withdrawal.rule === 'unknown'">
                <div class="finance-text-warning">{{ tt('savingsUnknownRule') }}</div>
                <div class="savings-box-more" role="button" @click="emit('edit')">{{ tt('Set when I can withdraw') }}</div>
            </template>
        </template>
        <div class="finance-text-warning" v-if="box.underIof">
            {{ tt('format.misc.savingsUnderIof', { amount: formatCents(box.underIof, box.currency), date: formatIsoDate(box.iofFreeDate) }) }}
        </div>
        <div class="finance-text-warning" v-if="box.rateDate && box.yieldKind !== 'none' && isRateStale(box.rateDate, new Date())">
            {{ tt('format.misc.savingsRateStale', { date: formatIsoDate(box.rateDate) }) }}
        </div>
        <div v-if="!box.rateDate && box.openLots > 0 && box.yieldKind !== 'none'">{{ tt('savingsNoRateYet') }}</div>
        <template v-if="expanded">
            <div v-if="box.pendingYield">{{ tt('savingsConfirmed') }} {{ formatCents(box.balance, box.currency) }}</div>
            <div v-if="box.monthYield">{{ tt('Earned this month') }} {{ formatCents(box.monthYield, box.currency) }}<template v-if="box.monthYieldEstimated"> ({{ tt('estimate') }})</template></div>
            <div v-if="box.inflation">
                {{ tt('format.misc.savingsVsIpcaMonth', { month: formatIpcaMonth(box.inflation.month), yield: formatRatePercent(box.inflation.monthYield), ipca: formatRatePercent(box.inflation.monthIpca) }) }}
                <span :class="box.inflation.aboveMonth ? 'finance-text-ok' : 'finance-text-warning'">{{ box.inflation.aboveMonth ? tt('Above inflation') : tt('Below inflation') }}</span>
            </div>
            <div v-if="box.inflation && box.inflation.has12">
                {{ tt('format.misc.savingsVsIpca12', { yield: formatRatePercent(box.inflation.yield12), ipca: formatRatePercent(box.inflation.ipca12) }) }}
                <span :class="box.inflation.above12 ? 'finance-text-ok' : 'finance-text-warning'">{{ box.inflation.above12 ? tt('Above inflation') : tt('Below inflation') }}</span>
            </div>
            <div v-if="box.dailyYield">{{ tt('format.misc.savingsDailyYield', { amount: formatCents(box.dailyYield, box.currency) }) }}</div>
            <div v-if="box.lastCheck">{{ tt('format.misc.savingsLastCheck', { date: formatDate(box.lastCheck.checkedUnixTime) }) }}</div>
            <div v-else>{{ tt('Never checked') }}</div>
        </template>
        <div class="savings-box-more" role="button" :aria-expanded="expanded"
            @click="expanded = !expanded">{{ tt('Details') }}</div>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import ExplainTip from '@/components/mobile/ExplainTip.vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import type { SavingsBoxResponse } from '@/models/finance_savings.ts';

import { basisPointsToPercent, formatRatePercent, getWithdrawalHelp, isRateStale } from '@/lib/finance/savings.ts';

import { getTaxKindOptions } from '@/lib/finance/save.ts';

defineProps<{ box: SavingsBoxResponse }>();
const emit = defineEmits<{ edit: [] }>();

const { tt, formatCents, formatDate, formatDateString: formatIsoDate } = useMobileFinancePage();

const expanded = ref<boolean>(false);

function yieldLabel(box: SavingsBoxResponse): string {
    const rate = basisPointsToPercent(box.yieldRateBp);
    const tax = getTaxKindOptions(tt).find(option => option.value === box.taxKind)?.title ?? box.taxKind;

    if (box.taxKind === 'exempt' && box.yieldKind !== 'none') {
        return tt('save.savingsRule');
    }

    switch (box.yieldKind) {
        case 'cdi_percent':
            return `${tt('format.misc.savingsCdiPercent', { rate })} · ${tax}`;
        case 'fixed_rate':
            return `${tt('format.misc.savingsFixedRate', { rate })} · ${tax}`;
        default:
            return `${tt('Does not yield')} · ${tax}`;
    }
}

// "2026-11-01" -> "11/2026": the IPCA is monthly, the day means nothing.
function formatIpcaMonth(date: string): string {
    const [year, month] = date.split('-');
    return `${month}/${year}`;
}
</script>

<style>
.save-jar-info {
    border-top: 1px solid var(--f7-list-border-color);
    margin-top: 10px;
    padding-top: 10px;
    font-size: 13px;
    line-height: 1.5;
}

.savings-box-more {
    color: var(--f7-theme-color);
    font-weight: 700;
    padding: 12px 0 4px;
}

.savings-box-withdrawal {
    display: flex;
    align-items: center;
    gap: 4px;
    padding-top: 8px;
}
</style>
