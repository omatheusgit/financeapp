<template>
    <v-dialog width="640" v-model="opened">
        <v-card class="pa-2">
            <template #title>{{ tt('Deposits') }}</template>
            <template #subtitle>{{ detail ? `${detail.name} · ${purposeLabel(detail)}` : '' }}</template>
            <v-card-text>
                <div class="text-center py-4" v-if="loadingDetail">
                    <v-progress-circular indeterminate size="24" />
                </div>
                <template v-else-if="detail">
                    <div class="text-medium-emphasis mb-2">{{ tt('savingsDepositsHint') }}</div>
                    <div class="text-center text-medium-emphasis py-4" v-if="detail.lots.length < 1">{{ tt('No money in this box') }}</div>
                    <v-list density="compact" v-else>
                        <v-list-item :key="lot.transactionId" v-for="lot in detail.lots">
                            <v-list-item-title>{{ ui.formatDate(lot.unixTime) }} · {{ tt('format.misc.savingsDaysHeld', { days: lot.tax.daysHeld }) }}</v-list-item-title>
                            <v-list-item-subtitle v-if="lot.remaining !== lot.amount">
                                {{ tt('format.misc.savingsLotPartial', { amount: ui.formatCents(lot.amount, detail.currency) }) }}
                            </v-list-item-subtitle>
                            <v-list-item-subtitle class="savings-lot-tax">
                                <span :class="lot.tax.iofPercent ? 'text-warning' : ''">{{ iofText(lot) }}</span>
                                · {{ irText(lot) }}
                                <template v-if="lot.unlockDate"> · {{ tt('format.misc.savingsLotUnlock', { date: ui.formatDateString(lot.unlockDate) }) }}</template>
                            </v-list-item-subtitle>
                            <template #append>
                                <div class="text-end">
                                    <div>{{ ui.formatCents(lot.remaining, detail.currency) }}</div>
                                    <div class="text-caption text-medium-emphasis" v-if="lot.gain">
                                        {{ tt('format.misc.savingsLotGain', { amount: ui.formatCents(lot.gain, detail.currency) }) }}
                                    </div>
                                </div>
                            </template>
                        </v-list-item>
                    </v-list>
    
                    <template v-if="detail.lots.length && detail.yieldKind !== 'none' && detail.rateDate">
                        <div class="text-subtitle-1 mt-4">{{ tt('If you redeem everything today') }}</div>
                        <div class="d-flex justify-space-between">
                            <span class="text-medium-emphasis">{{ tt('Estimated yield') }}</span>
                            <span>{{ ui.formatCents(detail.redemption.gain, detail.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between">
                            <span class="text-medium-emphasis">IOF</span>
                            <span>{{ ui.formatCents(detail.redemption.iof, detail.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between">
                            <span class="text-medium-emphasis">{{ tt('Income tax') }}</span>
                            <span>{{ ui.formatCents(detail.redemption.ir, detail.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between" v-if="detail.withdrawal.uncredited">
                            <span class="text-medium-emphasis">{{ tt('Yield not paid before the anniversary') }}</span>
                            <span>{{ ui.formatCents(-detail.withdrawal.uncredited, detail.currency) }}</span>
                        </div>
                        <div class="d-flex justify-space-between font-weight-bold">
                            <span>{{ tt('You would receive') }}</span>
                            <span>{{ ui.formatCents(detail.redemption.net, detail.currency) }}</span>
                        </div>
                        <div class="text-caption text-medium-emphasis mt-1">{{ tt('savingsTaxHint') }}</div>
                    </template>
    
                    <div class="text-subtitle-1 mt-4" v-if="detail.checks.length">{{ tt('Value checks') }}</div>
                    <v-list density="compact" v-if="detail.checks.length">
                        <v-list-item :key="check.id" v-for="check in detail.checks">
                            <v-list-item-title>{{ ui.formatDate(check.checkedUnixTime) }} · {{ checkKindLabel(check.kind) }}</v-list-item-title>
                            <v-list-item-subtitle>{{ tt('format.misc.savingsCheckTyped', { amount: ui.formatCents(check.typedValue, detail.currency) }) }}</v-list-item-subtitle>
                            <template #append>{{ check.kind === 'none' ? '' : ui.formatCents(check.amount, detail.currency) }}</template>
                        </v-list-item>
                    </v-list>
                </template>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" @click="opened = false">{{ tt('Close') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useSaveJarDetail } from '@/views/base/finance/save/jarDetail.ts';
import { useDesktopSaveUi } from './ui.ts';

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, loadingDetail, detail, checkKindLabel, purposeLabel, iofText, irText, open } = useSaveJarDetail(ui);

defineExpose({ open });
</script>

<style>
.savings-lot-tax {
    white-space: normal;
    -webkit-line-clamp: unset;
    line-clamp: unset;
}
</style>
