<template>
    <f7-popup push swipe-to-close :opened="opened" @popup:closed="opened = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="detail?.name || tt('Deposits')"></f7-nav-title>
            </f7-navbar>
            <f7-block class="text-align-center" v-if="loadingDetail"><f7-preloader /></f7-block>
            <template v-else-if="detail">
                <f7-block class="margin-bottom-half"><strong>{{ purposeLabel(detail) }}</strong></f7-block>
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
import { useSaveJarDetail } from '@/views/base/finance/save/jarDetail.ts';
import { useMobileSaveUi } from './financePageHelpers.ts';

const ui = useMobileSaveUi();
const { tt, formatCents, formatDate, formatDateString: formatIsoDate } = ui;
const { opened, loadingDetail, detail, checkKindLabel, purposeLabel, iofText, irText, open } = useSaveJarDetail(ui);

defineExpose({ open });
</script>
