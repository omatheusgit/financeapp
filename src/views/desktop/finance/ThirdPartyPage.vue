<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center flex-wrap">
                                <span>{{ tt('To receive back') }}</span>
                                <v-btn density="compact" color="default" variant="text" class="ms-2"
                                       :aria-label="tt('Refresh')" :icon="true" :disabled="loading"
                                       :loading="loading" @click="reload">
                                    <template #loader>
                                        <v-progress-circular indeterminate size="20"/>
                                    </template>
                                    <v-icon :icon="mdiRefresh" size="24" />
                                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                                </v-btn>
                            </div>
                        </template>

                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('thirdPartyPageHint', { tag: data?.tagName ?? '' }) }}</div>

                            <div class="mb-4" v-if="data?.tagFound">
                                <div class="text-caption text-medium-emphasis">{{ tt('thirdPartyTotal') }}</div>
                                <div class="text-h5">{{ formatCents(data.total) }}</div>
                            </div>

                            <EmptyState v-if="!loading && data && !data.entries.length" illustration="receipt"
                                        :title="data.tagFound ? tt('thirdPartyEmpty') : tt('thirdPartyNoTag', { tag: data.tagName })"
                                        :hint="tt(data.tagFound ? 'thirdPartyEmptyTaggedHint' : 'thirdPartyEmptyHint', { tag: data.tagName })" />

                            <div class="d-flex justify-center mb-4" v-if="!loading && data && !data.tagFound">
                                <v-btn color="primary" variant="flat" :loading="creatingTag" :disabled="creatingTag"
                                       @click="createTag">{{ tt('format.misc.createTag', { tag: data.tagName }) }}</v-btn>
                            </div>

                            <v-table density="comfortable" v-if="data?.entries.length">
                                <thead>
                                    <tr>
                                        <th>{{ tt('Date') }}</th>
                                        <th>{{ tt('Description') }}</th>
                                        <th class="text-end">{{ tt('Amount') }}</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr v-for="(e, index) in data.entries" :key="index">
                                        <td>{{ formatDate(e.time) }}</td>
                                        <td>{{ e.comment }}</td>
                                        <td class="text-end">{{ formatCents(e.amount) }}</td>
                                    </tr>
                                </tbody>
                            </v-table>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';
import { ref, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import type { ThirdPartyPendingResponse } from '@/models/finance_thirdparty.ts';

import services from '@/lib/services.ts';
import { TransactionTag } from '@/models/transaction_tag.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

import { mdiRefresh } from '@mdi/js';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const tagsStore = useTransactionTagsStore();

const loading = ref<boolean>(true);
const creatingTag = ref<boolean>(false);
const data = ref<ThirdPartyPendingResponse | null>(null);

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), data.value?.currency || userStore.currentUserDefaultCurrency);
}

function formatDate(unixTime: number): string {
    return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
}

function reload(): void {
    loading.value = true;

    services.getThirdPartyPending().then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

        if (e?.response?.data?.errorMessage) {
            desktopPageStore.addErrorToast({ error: e.response.data as never });
        } else if (!e?.processed) {
            desktopPageStore.addErrorToast('Unable to retrieve third-party spending');
        }
    }).finally(() => {
        loading.value = false;
    });
}

function createTag(): void {
    const name = data.value?.tagName;

    if (!name) {
        return;
    }

    creatingTag.value = true;

    tagsStore.saveTag({ tag: TransactionTag.createNewTag(name) }).then(() => {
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
