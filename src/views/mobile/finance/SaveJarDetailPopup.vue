<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="detail?.name || tt('Deposits')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-align-center" v-if="loadingDetail"><f7-preloader /></f7-block>
            <template v-else-if="detail">
                <f7-block class="text-color-gray">{{ tt('savingsDepositsHint') }}</f7-block>
                <f7-list strong inset dividers v-if="detail.lots.length">
                    <f7-list-item :key="lot.transactionId" v-for="lot in detail.lots"
                                  :title="`${formatDate(lot.unixTime)} · ${tt('format.misc.savingsDaysHeld', { days: lot.tax.daysHeld })}`"
                                  :after="formatCents(lot.remaining, detail.currency)">
                        <template #footer>
                            <div v-if="lot.remaining !== lot.amount">{{ tt('format.misc.savingsLotPartial', { amount: formatCents(lot.amount, detail.currency) }) }}</div>
                            <div :class="lot.tax.iofPercent ? 'finance-text-warning' : ''">{{ iofText(lot) }}</div>
                            <div>{{ irText(lot) }}</div>
                            <div v-if="lot.unlockDate">{{ tt('format.misc.savingsLotUnlock', { date: formatIsoDate(lot.unlockDate) }) }}</div>
                            <div v-if="lot.gain">{{ tt('format.misc.savingsLotGain', { amount: formatCents(lot.gain, detail.currency) }) }}</div>
                        </template>
                    </f7-list-item>
                </f7-list>
                <f7-block class="text-align-center text-color-gray" v-else>{{ tt('No money in this box') }}</f7-block>

                <template v-if="detail.lots.length && detail.yieldKind !== 'none' && detail.rateDate">
                    <f7-block-title>{{ tt('If you redeem everything today') }}</f7-block-title>
                    <f7-list strong inset dividers>
                        <f7-list-item :title="tt('Estimated yield')" :after="formatCents(detail.redemption.gain, detail.currency)" />
                        <f7-list-item title="IOF" :after="formatCents(detail.redemption.iof, detail.currency)" />
                        <f7-list-item :title="tt('Income tax')" :after="formatCents(detail.redemption.ir, detail.currency)" />
                        <f7-list-item :title="tt('Yield not paid before the anniversary')" v-if="detail.withdrawal.uncredited"
                                      :after="formatCents(-detail.withdrawal.uncredited, detail.currency)" />
                        <f7-list-item :title="tt('You would receive')" :after="formatCents(detail.redemption.net, detail.currency)" />
                    </f7-list>
                    <f7-block class="text-color-gray">{{ tt('savingsTaxHint') }}</f7-block>
                </template>

                <template v-if="detail.checks.length">
                    <f7-block-title>{{ tt('Value checks') }}</f7-block-title>
                    <f7-list strong inset dividers>
                        <f7-list-item :key="item.id" v-for="item in detail.checks"
                                      :title="`${formatDate(item.checkedUnixTime)} · ${checkKindLabel(item.kind)}`"
                                      :footer="tt('format.misc.savingsCheckTyped', { amount: formatCents(item.typedValue, detail.currency) })"
                                      :after="item.kind === 'none' ? '' : formatCents(item.amount, detail.currency)" />
                    </f7-list>
                </template>
            </template>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import type { SavingsBoxDetailResponse, SavingsBoxResponse, SavingsCheckKind, SavingsLotViewResponse } from '@/models/finance_savings.ts';

import services from '@/lib/services.ts';
import { basisPointsToPercent } from '@/lib/finance/savings.ts';

const { tt, formatCents, formatDate, formatDateString: formatIsoDate, handleError } = useMobileFinancePage();

const opened = ref<boolean>(false);
const loadingDetail = ref<boolean>(false);
const detail = ref<SavingsBoxDetailResponse | null>(null);

function checkKindLabel(kind: SavingsCheckKind): string {
    switch (kind) {
        case 'yield':
            return tt('It was yield');
        case 'deposit':
            return tt('It was a deposit I did not record');
        case 'withdrawal':
            return tt('It was a withdrawal I did not record');
        default:
            return tt('The value is right');
    }
}

function iofText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.iofNorm) {
        return tt('No IOF');
    }

    if (lot.tax.iofPercent) {
        return tt('format.misc.savingsIofUntil', { percent: lot.tax.iofPercent, date: formatIsoDate(lot.tax.iofFreeDate) });
    }

    return tt('IOF free');
}

function irText(lot: SavingsLotViewResponse): string {
    if (!lot.tax.irRateBp) {
        return tt('No income tax');
    }

    const rate = `${basisPointsToPercent(lot.tax.irRateBp)}%`;

    if (lot.tax.nextIrDate) {
        return tt('format.misc.savingsIrNext', { rate, next: `${basisPointsToPercent(lot.tax.nextIrRateBp)}%`, date: formatIsoDate(lot.tax.nextIrDate) });
    }

    return tt('format.misc.savingsIr', { rate });
}

function open(box: SavingsBoxResponse): void {
    detail.value = null;
    opened.value = true;
    loadingDetail.value = true;

    services.getSavingsBox({ accountId: box.accountId }).then(response => {
        detail.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve deposits');
    }).finally(() => {
        loadingDetail.value = false;
    });
}

defineExpose({ open });
</script>
