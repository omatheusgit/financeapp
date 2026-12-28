<template>
    <!-- What a savings box says about its money, on its card and on the card of the goal that owns it. -->
    <div class="save-jar-info">
        <div class="d-flex justify-space-between">
            <span class="text-medium-emphasis">{{ tt('How it yields') }}</span>
            <span>{{ yieldLabel }}</span>
        </div>
        <div class="d-flex justify-space-between">
            <span class="text-medium-emphasis">{{ tt('Deposited') }}</span>
            <span>{{ ui.formatCents(box.principal, box.currency) }}</span>
        </div>
        <div class="d-flex justify-space-between">
            <span class="text-medium-emphasis">{{ tt('Earned') }}</span>
            <span>{{ ui.formatCents(box.expected - box.principal, box.currency) }}</span>
        </div>
        <div class="savings-withdrawal" v-if="box.expected > 0">
            <div class="d-flex justify-space-between" v-if="box.withdrawal.iof">
                <span class="text-medium-emphasis">{{ tt('IOF (estimated)') }}</span>
                <span>{{ ui.formatCents(-box.withdrawal.iof, box.currency) }}</span>
            </div>
            <div class="d-flex justify-space-between" v-if="box.withdrawal.ir">
                <span class="text-medium-emphasis">{{ tt('Income tax (estimated)') }}</span>
                <span>{{ ui.formatCents(-box.withdrawal.ir, box.currency) }}</span>
            </div>
            <div class="d-flex justify-space-between" v-if="box.withdrawal.uncredited">
                <span class="text-medium-emphasis">{{ tt('Yield not paid before the anniversary') }}</span>
                <span>{{ ui.formatCents(-box.withdrawal.uncredited, box.currency) }}</span>
            </div>
            <div class="d-flex justify-space-between" v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.locked">
                <span class="text-medium-emphasis">{{ tt('Still locked') }}</span>
                <span>{{ ui.formatCents(-box.withdrawal.locked, box.currency) }}</span>
            </div>
            <v-divider class="my-2"/>
            <div class="d-flex align-center justify-space-between font-weight-bold">
                <span class="d-flex align-center">
                    {{ box.withdrawal.rule === 'unknown' ? tt('Estimated after taxes') : tt('You can withdraw today') }}
                    <explain-tip :title="tt('When can I withdraw?')" :text="getWithdrawalHelp(box, tt, ui.formatDateString)" />
                </span>
                <span>{{ ui.formatCents(box.withdrawal.rule === 'unknown' ? box.withdrawal.net : box.withdrawal.available, box.currency) }}</span>
            </div>
            <div class="text-caption text-medium-emphasis" v-if="box.withdrawal.rule !== 'unknown' && box.withdrawal.nextUnlockDate">
                {{ tt('format.misc.savingsNextUnlock', { amount: ui.formatCents(box.withdrawal.nextUnlockAmount, box.currency), date: ui.formatDateString(box.withdrawal.nextUnlockDate) }) }}
            </div>
            <template v-if="box.withdrawal.rule === 'unknown'">
                <div class="text-caption text-warning">{{ tt('savingsUnknownRule') }}</div>
                <v-btn class="px-0" variant="text" density="compact" color="primary"
                       @click="emit('edit')">{{ tt('Set when I can withdraw') }}</v-btn>
            </template>
        </div>
        <div class="text-caption text-warning mt-2" v-if="box.rateDate && box.yieldKind !== 'none' && isRateStale(box.rateDate, new Date())">
            {{ tt('format.misc.savingsRateStale', { date: ui.formatDateString(box.rateDate) }) }}
        </div>
        <div class="text-caption text-medium-emphasis mt-2" v-else-if="!box.rateDate && box.openLots > 0 && box.yieldKind !== 'none'">{{ tt('savingsNoRateYet') }}</div>
        <div class="mt-2 text-warning" v-if="box.underIof">
            {{ tt('format.misc.savingsUnderIof', { amount: ui.formatCents(box.underIof, box.currency), date: ui.formatDateString(box.iofFreeDate) }) }}
        </div>
        <v-expand-transition>
            <div class="savings-box-details mt-3" v-if="expanded">
                <div class="mb-2">{{ taxLabel(box.taxKind) }} · {{ assetClassLabel(box.assetClass) }}</div>
                <div class="d-flex justify-space-between" v-if="box.pendingYield">
                    <span class="text-medium-emphasis">{{ tt('savingsConfirmed') }}</span>
                    <span>{{ ui.formatCents(box.balance, box.currency) }}</span>
                </div>
                <div class="d-flex justify-space-between" v-if="box.monthYield">
                    <span class="text-medium-emphasis">{{ tt('Earned this month') }}</span>
                    <span>{{ ui.formatCents(box.monthYield, box.currency) }}<span class="text-medium-emphasis" v-if="box.monthYieldEstimated"> · {{ tt('estimate') }}</span></span>
                </div>
            <div class="mt-2" v-if="box.inflation">
                <div>
                    {{ tt('format.misc.savingsVsIpcaMonth', { month: formatIpcaMonth(box.inflation.month), yield: formatRatePercent(box.inflation.monthYield), ipca: formatRatePercent(box.inflation.monthIpca) }) }}
                    <span :class="box.inflation.aboveMonth ? 'text-success' : 'text-warning'">{{ box.inflation.aboveMonth ? tt('Above inflation') : tt('Below inflation') }}</span>
                </div>
                <div v-if="box.inflation.has12">
                    {{ tt('format.misc.savingsVsIpca12', { yield: formatRatePercent(box.inflation.yield12), ipca: formatRatePercent(box.inflation.ipca12) }) }}
                    <span :class="box.inflation.above12 ? 'text-success' : 'text-warning'">{{ box.inflation.above12 ? tt('Above inflation') : tt('Below inflation') }}</span>
                </div>
            </div>
            <div class="mt-2" v-if="box.dailyYield">
                {{ tt('format.misc.savingsDailyYield', { amount: ui.formatCents(box.dailyYield, box.currency) }) }}
            </div>
                <div class="text-caption text-medium-emphasis" v-if="box.rateDate && !isRateStale(box.rateDate, new Date())">
                    {{ tt('format.misc.savingsRateDate', { date: ui.formatDateString(box.rateDate) }) }}
                </div>
            <div class="mt-2 text-medium-emphasis" v-if="box.lastCheck">
                {{ tt('format.misc.savingsLastCheck', { date: ui.formatDate(box.lastCheck.checkedUnixTime) }) }}
            </div>
            <div class="mt-2 text-medium-emphasis" v-else>{{ tt('Never checked') }}</div>
            </div>
        </v-expand-transition>
        <v-btn class="px-0" variant="text" density="compact" color="primary" :aria-expanded="expanded"
               :append-icon="expanded ? mdiChevronUp : mdiChevronDown" @click="expanded = !expanded">{{ tt('Details') }}</v-btn>
    </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import ExplainTip from '@/components/desktop/ExplainTip.vue';

import { useDesktopSaveUi } from './ui.ts';

import type { SavingsBoxResponse, SavingsTaxKind, SavingsAssetClass } from '@/models/finance_savings.ts';

import { basisPointsToPercent, formatRatePercent, getWithdrawalHelp, isRateStale } from '@/lib/finance/savings.ts';
import { getTaxKindOptions, getAssetClassOptions } from '@/lib/finance/save.ts';

import { mdiChevronDown, mdiChevronUp } from '@mdi/js';

const props = defineProps<{ box: SavingsBoxResponse }>();
const emit = defineEmits<{ edit: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const expanded = ref<boolean>(false);

const yieldLabel = computed<string>(() => {
    const rate = basisPointsToPercent(props.box.yieldRateBp);

    if (props.box.taxKind === 'exempt' && props.box.yieldKind !== 'none') {
        return tt('save.savingsRule');
    }

    switch (props.box.yieldKind) {
        case 'cdi_percent':
            return tt('format.misc.savingsCdiPercent', { rate });
        case 'fixed_rate':
            return tt('format.misc.savingsFixedRate', { rate });
        default:
            return tt('Does not yield');
    }
});

function assetClassLabel(assetClass: SavingsAssetClass): string {
    return getAssetClassOptions(tt).find(option => option.value === (assetClass || 'reserve'))?.title ?? assetClass;
}

function taxLabel(kind: SavingsTaxKind): string {
    return getTaxKindOptions(tt).find(option => option.value === kind)?.title ?? kind;
}

// "2026-11-01" -> "11/2026": the IPCA is monthly, the day means nothing.
function formatIpcaMonth(date: string): string {
    const [year, month] = date.split('-');
    return `${month}/${year}`;
}
</script>

<style>
.save-jar-info {
    border-block-start: 1px solid rgba(var(--ebk-border), 0.12);
    margin-block-start: 8px;
    padding-block-start: 8px;
}
</style>
