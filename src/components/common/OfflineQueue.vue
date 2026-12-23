<template>
    <!-- plain elements only, shared by the desktop and the phone app -->
    <button type="button" class="offline-queue-chip" :class="{ 'offline-queue-chip-alert': rejectedCount > 0 }"
            v-if="!open && (store.entries.length > 0 || store.sentCount > 0 || store.goalLinkFailed)" @click="openPanel">
        {{ chipText }}
    </button>

    <div class="offline-queue-backdrop" v-if="open" @click.self="open = false">
        <div class="offline-queue-panel" role="dialog" aria-modal="true" :aria-label="tt('Entries saved on this device')">
            <div class="offline-queue-header">
                <strong>{{ tt('Entries saved on this device') }}</strong>
                <button type="button" @click="open = false">{{ tt('Close') }}</button>
            </div>
            <p>{{ tt('They are not in your balances until they are sent.') }}</p>
            <ul>
                <li :key="entry.key" v-for="entry in store.entries">
                    <div class="offline-queue-line">
                        <span>{{ describe(entry) }}</span>
                        <strong>{{ amount(entry) }}</strong>
                    </div>
                    <div class="offline-queue-muted">{{ details(entry) }}</div>
                    <div class="offline-queue-error" v-if="entry.error">
                        {{ entry.status === 'rejected' ? tt('Refused') : tt('Not sent yet') }}: {{ tt(`error.${entry.error.errorMessage}`) }}
                    </div>
                    <div class="offline-queue-actions">
                        <button type="button" v-if="entry.status === 'rejected'" :disabled="store.sending" @click="store.retry(entry.key)">{{ tt('Send again') }}</button>
                        <button type="button" class="offline-queue-danger" :disabled="store.sending" @click="discard(entry.key)">
                            {{ confirmingKey === entry.key ? tt('Tap again to discard') : tt('Discard') }}
                        </button>
                    </div>
                </li>
            </ul>
            <button type="button" class="offline-queue-primary" v-if="pendingCount > 0" :disabled="store.sending" @click="store.flush()">
                {{ store.sending ? tt('Sending...') : tt('Send now') }}
            </button>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useOfflineQueueStore } from '@/stores/offlineQueue.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { QueuedEntry } from '@/lib/offline_queue.ts';
import { TransactionType } from '@/core/transaction.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDateTime } = useI18n();

const store = useOfflineQueueStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();

const open = ref<boolean>(false);
const confirmingKey = ref<string>('');

const pendingCount = computed<number>(() => store.entries.filter(entry => entry.status === 'pending').length);
const rejectedCount = computed<number>(() => store.entries.length - pendingCount.value);

const chipText = computed<string>(() => {
    if (rejectedCount.value > 0) {
        return tt('Entries refused: {count}', { count: rejectedCount.value });
    } else if (pendingCount.value > 0) {
        return tt('Entries waiting to be sent: {count}', { count: pendingCount.value });
    } else if (store.goalLinkFailed) {
        return tt('The transaction was saved, but it was not linked to the goal');
    }

    return tt('Entries sent: {count}', { count: store.sentCount });
});

function openPanel(): void {
    if (store.entries.length > 0) {
        confirmingKey.value = '';
        open.value = true;
    } else {
        store.dismissNotices();
    }
}

function describe(entry: QueuedEntry): string {
    const category = transactionCategoriesStore.allTransactionCategoriesMap[entry.request.categoryId];
    const type = entry.request.type === TransactionType.Income ? tt('Income') : entry.request.type === TransactionType.Transfer ? tt('Transfer') : tt('Expense');
    return category ? `${type} · ${category.name}` : type;
}

function amount(entry: QueuedEntry): string {
    const currency = accountsStore.allAccountsMap[entry.request.sourceAccountId]?.currency;
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(entry.request.sourceAmount), currency);
}

function details(entry: QueuedEntry): string {
    return [
        formatDateTimeToShortDateTime(parseDateTimeFromUnixTime(entry.request.time)),
        accountsStore.allAccountsMap[entry.request.sourceAccountId]?.name,
        entry.request.comment
    ].filter(part => !!part).join(' · ');
}

function discard(key: string): void {
    if (confirmingKey.value === key) {
        store.discard(key);
        confirmingKey.value = '';
    } else {
        confirmingKey.value = key;
    }
}

watch(() => store.entries.length, length => {
    if (length === 0) {
        open.value = false;
    }
});

store.start();
</script>

<style>
.offline-queue-chip {
    position: fixed;
    top: 10px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 1500;
    width: max-content;
    max-width: calc(100% - 24px);
    padding: 10px 14px;
    border: 0;
    border-radius: 999px;
    font: 600 13px/1.3 inherit;
    font-family: inherit;
    color: #fff;
    background-color: #0b7a8f;
    box-shadow: 0 4px 14px rgba(0, 0, 0, .25);
    cursor: pointer;
}

/* above the phone's views and bottom bar, below its sheets and dialogs */
.framework7-root .offline-queue-chip {
    top: auto;
    bottom: calc(var(--f7-safe-area-bottom, 0px) + 96px);
    z-index: 5500;
}

.offline-queue-chip-alert {
    background-color: #b3261e;
}

.offline-queue-backdrop {
    position: fixed;
    inset: 0;
    z-index: 13500;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    background-color: rgba(0, 0, 0, .45);
}

.offline-queue-panel {
    box-sizing: border-box;
    width: 100%;
    max-width: 480px;
    max-height: 80%;
    overflow-y: auto;
    padding: 16px 16px calc(var(--f7-safe-area-bottom, 0px) + 16px);
    border-radius: 16px 16px 0 0;
    font-size: 14px;
    text-align: start;
    color: #1d1b20;
    background-color: #fff;
}

.dark .offline-queue-panel, .v-theme--dark .offline-queue-panel {
    color: #ececf1;
    background-color: #1c1c1f;
}

.offline-queue-panel ul {
    margin: 0;
    padding: 0;
    list-style: none;
}

.offline-queue-panel li {
    padding: 10px 0;
    border-top: 1px solid rgba(128, 128, 128, .3);
}

.offline-queue-panel button {
    width: auto;
    padding: 6px 12px;
    border: 1px solid rgba(128, 128, 128, .5);
    border-radius: 8px;
    font: inherit;
    color: inherit;
    background: transparent;
    cursor: pointer;
}

.offline-queue-panel .offline-queue-primary {
    width: 100%;
    border-color: #0b7a8f;
    color: #fff;
    background-color: #0b7a8f;
}

.offline-queue-panel .offline-queue-danger, .offline-queue-error {
    color: #d93a30;
}

.offline-queue-header, .offline-queue-line, .offline-queue-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}

.offline-queue-actions {
    justify-content: flex-end;
    margin-top: 6px;
}

.offline-queue-muted {
    opacity: .7;
    overflow-wrap: anywhere;
}
</style>
