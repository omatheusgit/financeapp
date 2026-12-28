<template>
    <f7-page ptr @ptr:refresh="reloadWithDone" @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left class="destination-title">{{ tt('Movements') }}</f7-nav-left>
            <f7-nav-right>
                <screen-help path="/finance/review" />
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/review" />

        <template #fixed>
            <main-tab-bar active="movements" />
        </template>

        <f7-block class="text-color-gray margin-bottom-half" data-tour="page-hint">{{ tt('reviewPageHint') }}</f7-block>

        <f7-block strong inset aria-hidden="true" class="review-page-skeleton skeleton-text" v-if="loading && !current">
            <div class="text-h5">0000,00</div>
            <p>Entry description</p>
            <p>Category · Account</p>
        </f7-block>
        <f7-block class="text-color-red text-align-center" v-else-if="failed">{{ tt('Could not load the entries to review.') }}</f7-block>

        <f7-block class="review-page-stack" v-else-if="current">
            <div ref="stack">
            <ReviewCardStack :item="current" :category="getCategory(current)" :account="getAccount(current)" :upcoming-count="upcoming.length"
                             :amount="formatAmount(current)" :amount-color="getAmountColor(current)"
                             :description="getDescription(current)" :date="formatDate(current)"
                             :progress-text="progressText" :can-undo="canUndo"
                             @confirm="confirmCard" @edit="edit" @undo="undo" />
            </div>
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
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ReviewCardStack from '@/components/common/ReviewCardStack.vue';

import { computed, nextTick, useTemplateRef } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useReviewPageBase } from '@/views/base/finance/ReviewPageBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';

import { announceReviewDone } from '@/lib/announce_saved.ts';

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

const stack = useTemplateRef<HTMLElement>('stack');

let firstShow = true;

// A copy of the confirmed card leaves to the side while the next one is already there to be used.
function sendCardAway(): void {
    const card = stack.value?.querySelector<HTMLElement>('.ebk-review__card');
    const stage = card?.parentElement;

    if (!card || !stage || document.documentElement.classList.contains('ebk-still') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    const copy = card.cloneNode(true) as HTMLElement;
    copy.classList.add('review-leaving');
    copy.setAttribute('aria-hidden', 'true');
    copy.inert = true;
    Object.assign(copy.style, { position: 'absolute', inset: '0 0 20px', zIndex: '1', pointerEvents: 'none', animation: 'none', transition: 'none' });
    stage.appendChild(copy);
    copy.animate([
        { transform: card.style.transform || 'none', opacity: 1 },
        { transform: 'translateX(110%) rotate(12deg)', opacity: 0 }
    ], { duration: 240, easing: 'ease-in', fill: 'forwards' }).finished.finally(() => copy.remove());
}

function confirmCard(): void {
    const last = !upcoming.value.length;
    sendCardAway();
    confirm();

    // the celebration waits for the card to leave
    if (last) {
        nextTick(() => window.setTimeout(announceReviewDone, 240));
    }
}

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
