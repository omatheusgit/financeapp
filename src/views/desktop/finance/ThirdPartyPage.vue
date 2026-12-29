<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :loading="loading" :disabled="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="flat" rounded="pill" :prepend-icon="mdiPlus" :disabled="loading"
                   data-tour="new" @click="form?.open()">{{ tt('save.new') }}</v-btn>
        </template>

        <template #content>
            <div class="text-medium-emphasis mb-3">{{ tt('loan.subtitle') }}</div>

            <v-skeleton-loader class="ebk-skeleton" type="heading, table-row@3" v-if="loading && !data" />

            <template v-if="data">
                <v-card class="mb-4 fiado-total">
                    <v-card-text class="d-flex align-baseline flex-wrap ga-3">
                        <span class="text-medium-emphasis">{{ tt('loan.toReceive') }}</span>
                        <span class="save-value">{{ formatCents(data.totalRemaining) }}</span>
                    </v-card-text>
                </v-card>

                <v-card class="mb-4" v-if="!data.loans.length">
                    <v-card-text>
                        <EmptyState illustration="receipt" :title="tt('loan.empty')" :hint="tt('loan.emptyHint')" />
                    </v-card-text>
                </v-card>

                <template v-else>
                    <v-tabs class="mb-3" color="primary" v-model="tab">
                        <v-tab value="open">{{ tt('loan.open') }}</v-tab>
                        <v-tab value="closed">{{ tt('loan.closed') }}</v-tab>
                    </v-tabs>
                    <div class="text-medium-emphasis mb-4" v-if="!shown.length">{{ tt(tab === 'open' ? 'loan.noOpen' : 'loan.noClosed') }}</div>
                    <v-row>
                        <v-col cols="12" md="6" lg="4" :key="loan.id" v-for="loan in shown">
                            <loan-card :loan="loan" @receive="receiveDialog?.open(loan)" @charge="chargeDialog?.open(loan)"
                                       @interest="interestDialog?.open(loan)" @history="historyDialog?.open(loan)"
                                       @edit="form?.open(loan)" @write-off="writeOffDialog?.open(loan)" />
                        </v-col>
                    </v-row>
                </template>

                <v-card class="mt-4 fiado-unlinked" v-if="data.unlinked.length">
                    <v-card-item :title="tt('loan.unlinked')" :subtitle="tt('loan.unlinkedHint')" />
                    <v-card-text>
                        <v-list density="comfortable">
                            <v-list-item :key="entry.transactionId" v-for="entry in data.unlinked">
                                <v-list-item-title class="text-wrap">{{ entry.comment || tt('loan.expense') }}</v-list-item-title>
                                <v-list-item-subtitle>{{ formatDate(entry.time) }} · {{ formatCents(entry.amount) }}</v-list-item-subtitle>
                                <template #append>
                                    <v-btn color="primary" variant="tonal" rounded="pill" @click="form?.open(undefined, entry)">{{ tt('loan.turnInto') }}</v-btn>
                                </template>
                            </v-list-item>
                        </v-list>
                    </v-card-text>
                </v-card>

                <!-- the tag that lists an expense here; recording a loan creates it on its own -->
                <div class="d-flex align-center flex-wrap ga-3 mt-4" v-if="tagName">
                    <span class="text-medium-emphasis">{{ tt('format.misc.loanTagHint', { tag: tagName }) }}</span>
                    <v-btn color="primary" variant="tonal" rounded="pill" :loading="creatingTag" :disabled="creatingTag"
                           @click="createTag">{{ tt('format.misc.createTag', { tag: tagName }) }}</v-btn>
                </div>
            </template>

            <loan-form-dialog ref="form" :unlinked="data?.unlinked ?? []" @changed="reload" />
            <loan-receive-dialog ref="receiveDialog" @changed="reload" />
            <loan-charge-dialog ref="chargeDialog" />
            <loan-interest-dialog ref="interestDialog" @changed="reload" />
            <loan-history-dialog ref="historyDialog" />
            <loan-write-off-dialog ref="writeOffDialog" @changed="reload" />
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import LoanCard from './loans/LoanCard.vue';
import LoanFormDialog from './loans/LoanFormDialog.vue';
import LoanReceiveDialog from './loans/LoanReceiveDialog.vue';
import LoanChargeDialog from './loans/LoanChargeDialog.vue';
import LoanInterestDialog from './loans/LoanInterestDialog.vue';
import LoanHistoryDialog from './loans/LoanHistoryDialog.vue';
import LoanWriteOffDialog from './loans/LoanWriteOffDialog.vue';
import { computed, onMounted, ref, useTemplateRef } from 'vue';

import { useLoanUi } from './loans/ui.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import { isLoanClosed, sortLoans } from '@/lib/finance/loans.ts';
import services from '@/lib/services.ts';
import { TransactionTag } from '@/models/transaction_tag.ts';
import type { Loan, LoanSummaryResponse } from '@/models/finance_loans.ts';

import { mdiPlus, mdiRefresh } from '@mdi/js';

const ui = useLoanUi();
const { tt, formatCents, formatDate } = ui;
const accountsStore = useAccountsStore();
const desktopPageStore = useDesktopPageStore();
const tagsStore = useTransactionTagsStore();

const loading = ref<boolean>(true);
const data = ref<LoanSummaryResponse | null>(null);
const tab = ref<'open' | 'closed'>('open');
// the name of the tag, only while it does not exist
const tagName = ref<string>('');
const creatingTag = ref<boolean>(false);

const form = useTemplateRef<InstanceType<typeof LoanFormDialog>>('form');
const receiveDialog = useTemplateRef<InstanceType<typeof LoanReceiveDialog>>('receiveDialog');
const chargeDialog = useTemplateRef<InstanceType<typeof LoanChargeDialog>>('chargeDialog');
const interestDialog = useTemplateRef<InstanceType<typeof LoanInterestDialog>>('interestDialog');
const historyDialog = useTemplateRef<InstanceType<typeof LoanHistoryDialog>>('historyDialog');
const writeOffDialog = useTemplateRef<InstanceType<typeof LoanWriteOffDialog>>('writeOffDialog');

const shown = computed<Loan[]>(() => sortLoans((data.value?.loans ?? []).filter(loan => isLoanClosed(loan) === (tab.value === 'closed'))));

function reload(): void {
    loading.value = true;

    Promise.all([services.getLoanSummary(), services.getThirdPartyPending(), accountsStore.loadAllAccounts({ force: false })]).then(([response, pending]) => {
        data.value = response.data?.result ?? null;
        tagName.value = pending.data?.result && !pending.data.result.tagFound ? pending.data.result.tagName : '';
    }).catch(error => {
        ui.handleError(error, 'Unable to retrieve the loans');
    }).finally(() => {
        loading.value = false;
    });
}

function createTag(): void {
    creatingTag.value = true;

    tagsStore.saveTag({ tag: TransactionTag.createNewTag(tagName.value) }).then(() => {
        reload();
    }).catch(error => {
        if (!error.processed) {
            desktopPageStore.addErrorToast(error);
        }
    }).finally(() => {
        creatingTag.value = false;
    });
}

onMounted(() => {
    reload();
});
</script>
