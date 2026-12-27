<template>
    <!-- Put in the "fixed" slot of a page: the bar must sit outside the scrolling content. -->
    <f7-toolbar tabbar icons bottom class="main-tabbar">
        <f7-link class="link main-tabbar-item main-tabbar-home" :class="{ 'tab-link-active': active === 'home' }"
                 href="#" :aria-label="tt('Home')" :aria-current="active === 'home' ? 'page' : undefined"
                 @click="open('/')">
            <f7-icon :f7="active === 'home' ? 'house_fill' : 'house'" aria-hidden="true"></f7-icon>
            <span class="tabbar-label">{{ tt('Home') }}</span>
        </f7-link>
        <f7-link class="link main-tabbar-item main-tabbar-movements" data-tour="tab-movements" :class="{ 'tab-link-active': active === 'movements' }"
                 href="#" :aria-label="tt('Movements')" :aria-current="active === 'movements' ? 'page' : undefined"
                 @click="open(`/transaction/list?root=1&dateType=${DateRange.ThisMonth.type}`)">
            <f7-icon :f7="active === 'movements' ? 'square_list_fill' : 'square_list'" aria-hidden="true"></f7-icon>
            <span class="tabbar-label">{{ tt('Movements') }}</span>
        </f7-link>
        <!-- the add button must have the "dragenabled" class, otherwise the popover disappears immediately after the second long press -->
        <f7-link ref="addButton" class="link dragenabled main-tabbar-add"
                 href="/transaction/add"
                 :aria-label="tt('Add Transaction')"
                 @taphold="openTemplatePopover">
            <span class="main-tabbar-add-circle" data-tour="add">
                <f7-icon f7="plus" aria-hidden="true"></f7-icon>
            </span>
        </f7-link>
        <f7-link class="link main-tabbar-item main-tabbar-plan" data-tour="tab-plan" :class="{ 'tab-link-active': active === 'plan' }"
                 href="#" :aria-label="tt('Plan')" :aria-current="active === 'plan' ? 'page' : undefined"
                 @click="open('/finance')">
            <f7-icon :f7="active === 'plan' ? 'square_grid_2x2_fill' : 'square_grid_2x2'" aria-hidden="true"></f7-icon>
            <span class="tabbar-label">{{ tt('Plan') }}</span>
        </f7-link>
        <f7-link class="link main-tabbar-item main-tabbar-more" data-tour="tab-more" :class="{ 'tab-link-active': active === 'more' }"
                 href="#" :aria-label="tt('More')" :aria-current="active === 'more' ? 'page' : undefined"
                 @click="open('/settings')">
            <f7-icon :f7="active === 'more' ? 'ellipsis_circle_fill' : 'ellipsis_circle'" aria-hidden="true"></f7-icon>
            <span class="tabbar-label">{{ tt('More') }}</span>
        </f7-link>
    </f7-toolbar>

    <f7-popover class="template-popover-menu" :target-el="addButton?.$el" v-model:opened="showTemplatePopover">
        <f7-list dividers v-if="hasAddMenuItems">
            <f7-list-item key="AIClipboardTextRecognition" link="#" no-chevron popover-close
                          :title="tt('AI Clipboard Text Recognition')"
                          @click="addByRecognizingClipboardText"
                          v-if="isTransactionFromAITextRecognitionEnabled()">
                <template #media>
                    <f7-icon f7="wand_stars"></f7-icon>
                </template>
            </f7-list-item>
            <f7-list-item key="AIImageRecognition" link="#" no-chevron popover-close
                          :title="tt('AI Image Recognition')"
                          @click="showReceiptSheet = true"
                          v-if="isTransactionFromAIImageRecognitionEnabled()">
                <template #media>
                    <f7-icon f7="wand_stars"></f7-icon>
                </template>
            </f7-list-item>
            <f7-list-item popover-close :key="template.id" :title="template.name"
                          :link="'/transaction/add?templateId=' + template.id"
                          v-for="template in templates">
                <template #media>
                    <f7-icon f7="doc_plaintext"></f7-icon>
                </template>
            </f7-list-item>
        </f7-list>
    </f7-popover>

    <a-i-image-recognition-sheet ref="receiptSheet"
                                 v-model:show="showReceiptSheet"
                                 @recognition:change="onReceiptRecognitionChanged"/>
</template>

<script setup lang="ts">
import AIImageRecognitionSheet, { type AIImageRecognitionResult } from '@/components/mobile/AIImageRecognitionSheet.vue';

import { ref, computed, useTemplateRef } from 'vue';
import { f7 } from 'framework7-vue';

import { useI18n } from '@/locales/helpers.ts';
import { isiOS } from '@/lib/ui/mobile.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';

import { DateRange } from '@/core/datetime.ts';
import { TransactionTemplate } from '@/models/transaction_template.ts';

import { isFunction } from '@/lib/common.ts';
import {
    isTransactionFromAITextRecognitionEnabled,
    isTransactionFromAIImageRecognitionEnabled
} from '@/lib/server_settings.ts';
import logger from '@/lib/logger.ts';

type AIImageRecognitionSheetType = InstanceType<typeof AIImageRecognitionSheet>;

defineProps<{
    active: 'home' | 'movements' | 'plan' | 'more';
}>();

const { tt } = useI18n();

const settingsStore = useSettingsStore();
const transactionTemplatesStore = useTransactionTemplatesStore();

const addButton = useTemplateRef<{ $el: HTMLElement }>('addButton');
const receiptSheet = useTemplateRef<AIImageRecognitionSheetType>('receiptSheet');

const showTemplatePopover = ref<boolean>(false);
const showReceiptSheet = ref<boolean>(false);

const templates = computed<TransactionTemplate[]>(() => transactionTemplatesStore.allVisibleNormalTemplates);
const hasAddMenuItems = computed<boolean>(() => isTransactionFromAITextRecognitionEnabled() || isTransactionFromAIImageRecognitionEnabled() || (templates.value && templates.value.length > 0));

// Switching items does not stack screens. Tapping the screen already open goes back to its top.
function open(url: string): void {
    const router = f7.views.main.router;

    if (router.currentRoute.path === url.split('?')[0]) {
        const content = document.querySelector('.view-main .page-current .page-content');
        content?.scrollTo({ top: 0, behavior: 'smooth' });
        return;
    }

    router.navigate(url, { reloadAll: true, clearPreviousHistory: true });
}

function openTemplatePopover(): void {
    // Screens other than the home do not load the templates themselves.
    transactionTemplatesStore.loadAllNormalTemplates({ force: false }).then(showPopover).catch(showPopover);
}

function showPopover(): void {
    if (hasAddMenuItems.value) {
        showTemplatePopover.value = true;
    }
}

function addByRecognizingClipboardText(): void {
    const add = (text: string): void => {
        f7.views.main.router.navigate('/transaction/add', {
            props: {
                autoRecognizeClipboardText: text
            }
        });
    };

    if (navigator.clipboard && isFunction(navigator.clipboard.readText) && !isiOS()) {
        navigator.clipboard.readText().then(text => {
            add(text && text.trim() ? text.trim() : '');
        }).catch(error => {
            logger.error('failed to read clipboard', error);
            add('');
        });
    } else {
        add('');
    }
}

function openReceiptRecognition(image?: Blob): void {
    if (image) {
        receiptSheet.value?.loadImage(image);
    }

    showReceiptSheet.value = true;
}

function onReceiptRecognitionChanged(result: AIImageRecognitionResult): void {
    const recognized = result.response;
    const autoUploadRecognizedImage = settingsStore.appSettings.autoUploadTransactionPictureForAIRecognition;
    const params: string[] = [];

    if (recognized.type) {
        params.push(`type=${recognized.type}`);
    }

    if (recognized.time) {
        params.push(`time=${recognized.time}`);
    }

    if (recognized.categoryId) {
        params.push(`categoryId=${recognized.categoryId}`);
    }

    if (recognized.sourceAccountId) {
        params.push(`accountId=${recognized.sourceAccountId}`);
    }

    if (recognized.destinationAccountId) {
        params.push(`destinationAccountId=${recognized.destinationAccountId}`);
    }

    if (recognized.sourceAmount) {
        params.push(`amount=${recognized.sourceAmount}`);
    }

    if (recognized.destinationAmount) {
        params.push(`destinationAmount=${recognized.destinationAmount}`);
    }

    if (recognized.tagIds) {
        params.push(`tagIds=${recognized.tagIds.join(',')}`);
    }

    if (recognized.comment) {
        params.push(`comment=${encodeURIComponent(recognized.comment)}`);
    }

    params.push(`noTransactionDraft=true`);

    f7.views.main.router.navigate(`/transaction/add?${params.join('&')}`, {
        props: {
            autoUploadPicture: autoUploadRecognizedImage ? result.imageFile : undefined
        }
    });
}

defineExpose({
    addByRecognizingClipboardText,
    openReceiptRecognition
});
</script>

<style>
/* Fixed sizes on purpose: the bar does not follow the "text size" setting. */
.page:has(> .main-tabbar) {
    --f7-tabbar-icons-height: 58px;
    --f7-toolbar-height: 58px;
}

.page > .main-tabbar ~ .page-content::after {
    content: '';
    display: block;
    height: 24px;
}

.toolbar.main-tabbar {
    background-color: var(--f7-list-strong-bg-color);
    backdrop-filter: none;
    border-top: 1px solid var(--f7-list-border-color);
}

.toolbar.main-tabbar::before,
.toolbar.main-tabbar .toolbar-inner::before {
    display: none;
}

.toolbar.main-tabbar,
.toolbar.main-tabbar .toolbar-inner {
    overflow: visible;
}

.toolbar.main-tabbar .toolbar-inner {
    padding-inline: 4px;
}

.toolbar.main-tabbar .link {
    min-width: 0;
    padding-inline: 0;
    overflow: visible;
}

.toolbar.main-tabbar .link.main-tabbar-item {
    color: var(--f7-tabbar-link-inactive-color, #8e8e93);
}

/* With "+" in the middle, each side has half the width. "Movimentações" needs more than "Início". */
.toolbar.main-tabbar .link.main-tabbar-home {
    flex: 0 0 calc((100% - 60px) * 0.215);
}

.toolbar.main-tabbar .link.main-tabbar-movements {
    flex: 0 0 calc((100% - 60px) * 0.285);
}

.toolbar.main-tabbar .link.main-tabbar-plan,
.toolbar.main-tabbar .link.main-tabbar-more {
    flex: 0 0 calc((100% - 60px) * 0.25);
}

.toolbar.main-tabbar .link.main-tabbar-add {
    flex: 0 0 60px;
}

.toolbar.main-tabbar .link i {
    font-size: 24px;
    width: 24px;
    height: 24px;
    line-height: 24px;
}

.toolbar.main-tabbar .link i + span.tabbar-label {
    margin-top: 2px;
}

.toolbar.main-tabbar .link .tabbar-label {
    font-size: 11px;
    letter-spacing: -0.01em;
    font-weight: 600;
    white-space: nowrap;
}

.toolbar.main-tabbar .link.main-tabbar-item.tab-link-active {
    color: var(--f7-theme-color);
}

.toolbar.main-tabbar .link.main-tabbar-item.tab-link-active .tabbar-label {
    font-weight: 700;
}

.main-tabbar-add-circle {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 54px;
    height: 54px;
    margin-top: -20px;
    border-radius: 50%;
    background-color: var(--f7-theme-color);
    color: #fff;
    box-shadow: 0 6px 16px rgba(47, 76, 192, 0.35);
}

.dark .main-tabbar-add-circle {
    color: var(--ebk-dark-on-brand);
}

.toolbar.main-tabbar .link .main-tabbar-add-circle i {
    font-size: 28px;
    width: 28px;
    height: 28px;
    line-height: 28px;
}

.template-popover-menu .popover-inner {
    max-height: 400px;
    overflow-y: auto;
}

/* Title of the screens reached straight from the bar: large, on the left, no back arrow. */
.navbar .destination-title {
    padding-inline-start: 4px;
    font-size: 22px;
    font-weight: 700;
    letter-spacing: -0.01em;
}
</style>
