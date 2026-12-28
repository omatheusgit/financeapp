<template>
    <f7-page ptr @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Bills and statements')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/third-party" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/third-party" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block strong inset class="margin-vertical-half" v-if="data?.tagFound">
            <div class="text-color-gray">{{ tt('thirdPartyTotal') }}</div>
            <div class="text-h5">{{ formatCents(data.total) }}</div>
        </f7-block>

        <f7-list strong inset dividers class="third-party-list margin-vertical-half" :class="{ 'skeleton-text': loading && !data }">
            <template v-if="loading && !data">
                <f7-list-item aria-hidden="true" class="third-party-skeleton" title="Entry description" after="0000,00"
                              footer="00/00/0000" :key="index" v-for="index in 3" />
            </template>
            <f7-list-item v-if="!loading && data && !data.entries.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="receipt"
                                :title="data.tagFound ? tt('thirdPartyEmpty') : tt('thirdPartyNoTag', { tag: data.tagName })"
                                :hint="tt(data.tagFound ? 'thirdPartyEmptyTaggedHint' : 'thirdPartyEmptyHint', { tag: data.tagName })" />
                </template>
            </f7-list-item>
            <f7-list-item :key="index" :title="e.comment || formatDate(e.time)"
                          :footer="e.comment ? formatDate(e.time) : ''" v-for="(e, index) in data?.entries ?? []">
                <template #after><span class="text-expense">{{ formatCents(e.amount) }}</span></template>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half" v-if="!loading && data && !data.tagFound">
            <f7-button fill large :class="{ disabled: creatingTag }" @click="createTag">{{ tt('format.misc.createTag', { tag: data.tagName }) }}</f7-button>
        </f7-block>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" data-tour="page-hint">{{ tt('thirdPartyPageHint', { tag: data?.tagName ?? '' }) }}</f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { ref } from 'vue';

import { useMobileFinancePage } from './financePageHelpers.ts';

import { useTransactionTagsStore } from '@/stores/transactionTag.ts';

import type { ThirdPartyPendingResponse } from '@/models/finance_thirdparty.ts';

import services from '@/lib/services.ts';
import { TransactionTag } from '@/models/transaction_tag.ts';

const { tt, formatCents, formatDate, handleError } = useMobileFinancePage();

const tagsStore = useTransactionTagsStore();

const loading = ref<boolean>(true);
const creatingTag = ref<boolean>(false);
const data = ref<ThirdPartyPendingResponse | null>(null);

function reload(done?: () => void): void {
    loading.value = true;

    services.getThirdPartyPending().then(response => {
        data.value = response.data?.result ?? null;
    }).catch(error => {
        handleError(error, 'Unable to retrieve third-party spending');
    }).finally(() => {
        loading.value = false;
        done?.();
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
        handleError(error, 'Unable to add tag');
    }).finally(() => {
        creatingTag.value = false;
    });
}

reload();
</script>
