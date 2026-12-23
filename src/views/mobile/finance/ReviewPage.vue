<template>
    <f7-page ptr @ptr:refresh="reloadWithDone" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left class="destination-title">{{ tt('Movements') }}</f7-nav-left>
        </f7-navbar>

        <section-tabs current="/finance/review" />

        <template #fixed>
            <main-tab-bar active="movements" />
        </template>

        <f7-block class="text-color-gray margin-bottom-half">{{ tt('reviewPageHint') }}</f7-block>

        <f7-block class="text-align-center" v-if="loading && !current">
            <f7-preloader></f7-preloader>
        </f7-block>
        <f7-block class="text-color-red text-align-center" v-else-if="failed">{{ tt('Could not load the entries to review.') }}</f7-block>

        <f7-block class="review-page-stack" v-else-if="current">
            <ReviewCardStack :item="current" :category="getCategory(current)" :account="getAccount(current)" :upcoming-count="upcoming.length"
                             :amount="formatAmount(current)" :amount-color="getAmountColor(current)"
                             :description="getDescription(current)" :date="formatDate(current)"
                             :progress-text="progressText" :can-undo="canUndo"
                             @confirm="confirm" @edit="edit" @undo="undo" />
        </f7-block>

        <f7-block v-else>
            <EmptyState illustration="receipt" :title="totalCount ? tt('All reviewed') : tt('Nothing to review')"
                        :hint="tt('emptyStateReviewHint')">
                <f7-button small round outline :text="tt('Undo')" v-if="canUndo" @click="undo"></f7-button>
            </EmptyState>
        </f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ReviewCardStack from '@/components/common/ReviewCardStack.vue';

import { computed } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useReviewPageBase } from '@/views/base/finance/ReviewPageBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();

const environmentsStore = useEnvironmentsStore();

const {
    loading,
    failed,
    current,
    upcoming,
    canUndo,
    totalCount,
    reviewedCount,
    load,
    confirm,
    undo,
    getCategory,
    getAccount,
    getDescription,
    formatAmount,
    getAmountColor,
    formatDate
} = useReviewPageBase(() => environmentsStore.framework7DarkMode || false);

const progressText = computed<string>(() => tt('format.misc.reviewProgress', { done: reviewedCount.value, total: totalCount.value }));

let firstShow = true;

function edit(): void {
    const item = current.value;

    if (item) {
        props.f7router.navigate(`/transaction/edit?id=${item.id}&type=${item.type}`);
    }
}

function reload(done?: () => void): void {
    load().then(() => {
        done?.();
    }).catch(error => {
        done?.();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function reloadWithDone(done: () => void): void {
    reload(done);
}

// back from the edit page: the entry may have changed
function onPageAfterIn(): void {
    if (firstShow) {
        firstShow = false;
        return;
    }

    reload();
}

reload();
</script>

<style>
.review-page-stack {
    padding-bottom: 24px;
}
</style>
