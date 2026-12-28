<template>
    <!-- One tap: every account in one list, grouped by kind, with its logo and balance. -->
    <f7-sheet class="account-picker" swipe-to-close swipe-handler=".swipe-handler"
              :opened="show" @sheet:closed="onClosed">
        <f7-toolbar class="toolbar-with-swipe-handler">
            <div class="swipe-handler"></div>
            <div class="left">
                <f7-link sheet-close icon-f7="xmark" :aria-label="tt('Close')"></f7-link>
            </div>
        </f7-toolbar>
        <div class="account-picker-content">
            <strong class="account-picker-title">{{ title }}</strong>
            <label class="account-picker-search">
                <f7-icon f7="search" aria-hidden="true"></f7-icon>
                <input type="text" autocomplete="off" :placeholder="tt('Find account')" :aria-label="tt('Find account')" v-model="filter" />
            </label>
            <template :key="group.category" v-for="group in groups">
                <div class="account-picker-group">{{ tt(group.name) }}</div>
                <f7-list strong inset dividers class="no-margin-vertical">
                    <f7-list-item link="#" no-chevron :key="account.id" :title="account.name" :footer="balanceText(account)"
                                  v-for="account in group.accounts" @click="pick(account.id)">
                        <template #media>
                            <span :class="getItemBadgeClass('account', account)">
                                <ItemIcon :icon-type="getIconType('account', account.iconType)" :icon-id="account.icon" :color="account.color"></ItemIcon>
                            </span>
                        </template>
                        <template #after>
                            <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="account.id === modelValue"></f7-icon>
                        </template>
                    </f7-list-item>
                </f7-list>
            </template>
            <div class="account-picker-group" v-if="!groups.length">{{ tt('No available account') }}</div>
        </div>
    </f7-sheet>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { getIconType } from '@/lib/icon.ts';
import { getItemBadgeClass } from '@/lib/tone.ts';
import type { Account, CategorizedAccountWithDisplayBalance } from '@/models/account.ts';

const props = defineProps<{
    show: boolean;
    title: string;
    modelValue: string;
    items: CategorizedAccountWithDisplayBalance[];
    balanceText: (account: Account) => string;
}>();

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'update:modelValue', value: string): void;
}>();

const { tt } = useI18n();

const filter = ref<string>('');

const groups = computed<CategorizedAccountWithDisplayBalance[]>(() => {
    const text = filter.value.trim().toLocaleLowerCase();

    return props.items
        .map(group => ({ ...group, accounts: group.accounts.filter(account => account.name.toLocaleLowerCase().includes(text)) }))
        .filter(group => group.accounts.length > 0);
});

function pick(id: string): void {
    emit('update:modelValue', id);
    emit('update:show', false);
}

function onClosed(): void {
    filter.value = '';
    emit('update:show', false);
}
</script>

<style>
.sheet-modal.account-picker {
    height: auto;
    max-height: 80%;
}

.account-picker-title {
    display: block;
    margin-bottom: 8px;
    text-align: center;
    font-size: 16px;
}

.account-picker-content {
    margin-top: calc(var(--f7-toolbar-height) + 8px);
    max-height: calc(80vh - var(--f7-toolbar-height) - 8px);
    overflow-y: auto;
    padding-bottom: calc(12px + var(--f7-safe-area-bottom));
}

.account-picker-search {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 40px;
    margin: 4px calc(16px + var(--f7-safe-area-right)) 0 calc(16px + var(--f7-safe-area-left));
    padding: 0 14px;
    border-radius: 12px;
    background: var(--f7-list-strong-bg-color);
}

.account-picker-search i {
    font-size: 16px;
    opacity: 0.6;
}

.account-picker-search input {
    flex: 1;
    min-width: 0;
    font-size: 16px;
    color: var(--f7-text-color);
}

.account-picker-group {
    margin: 12px calc(32px + var(--f7-safe-area-right)) 4px calc(32px + var(--f7-safe-area-left));
    font-size: 13px;
    font-weight: 600;
    color: var(--f7-list-item-footer-text-color);
}
</style>
