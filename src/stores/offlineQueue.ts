// Keeps the offline entries (issue #165) and sends them when the server can be reached again.
import { computed, ref } from 'vue';
import { defineStore } from 'pinia';

import { useTransactionsStore } from './transaction.ts';

import type { Transaction, TransactionCreateRequest } from '@/models/transaction.ts';
import {
    OFFLINE_QUEUE_STORAGE_KEY,
    type QueuedEntry,
    readQueue,
    putQueuedEntry,
    updateQueuedEntry,
    removeQueuedEntry,
    sendQueuedEntries
} from '@/lib/offline_queue.ts';
import { TemplateType } from '@/core/template.ts';
import { buildTransactionGoalContribution } from '@/lib/finance/goals.ts';
import { isCurrentlyOffline } from '@/lib/offline.ts';
import { getCurrentUserInfo, isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

const RETRY_INTERVAL_MILLISECONDS = 20 * 1000;

export const useOfflineQueueStore = defineStore('offlineQueue', () => {
    const allEntries = ref<QueuedEntry[]>(readQueue(localStorage));
    const username = ref<string>('');
    const sending = ref<boolean>(false);
    // entries sent since the user last closed the notice
    const sentCount = ref<number>(0);
    const goalLinkFailed = ref<boolean>(false);
    const queuedResults = new WeakMap<Transaction, string>();
    let started = false;
    let prepared = false;

    const entries = computed<QueuedEntry[]>(() => allEntries.value.filter(entry => entry.username === username.value));

    function refresh(): void {
        allEntries.value = readQueue(localStorage);
        username.value = isUserLogined() && isUserUnlocked() ? getCurrentUserInfo()?.username ?? '' : '';
    }

    // Returns false when the entry could not be stored, so the caller reports that nothing was saved.
    function enqueue(transaction: Transaction, request: TransactionCreateRequest): boolean {
        const owner = getCurrentUserInfo()?.username;

        if (!owner) {
            return false;
        }

        const key = request.clientSessionId || generateRandomUUID();

        try {
            putQueuedEntry(localStorage, {
                key: key,
                username: owner,
                request: { ...request, clientSessionId: key },
                createdAt: Date.now(),
                status: 'pending'
            });
        } catch (error) {
            logger.error('failed to store offline transaction', error);
            return false;
        }

        queuedResults.set(transaction, key);
        refresh();
        return true;
    }

    // True when saveTransaction resolved with an entry that is only on this device.
    function isQueued(transaction: Transaction): boolean {
        return queuedResults.has(transaction);
    }

    function linkGoalLater(transaction: Transaction, goalId: string): void {
        const key = queuedResults.get(transaction);

        if (key && goalId) {
            updateQueuedEntry(localStorage, key, { goalId });
            refresh();
        }
    }

    async function linkGoal(goalId: string, transactionId: string, amount: number): Promise<void> {
        const request = buildTransactionGoalContribution(goalId, transactionId, amount);

        if (!request) {
            return;
        }

        try {
            const response = await services.addGoalContribution(request);

            if (!response.data?.success) {
                goalLinkFailed.value = true;
            }
        } catch {
            goalLinkFailed.value = true;
        }
    }

    async function sendPending(): Promise<void> {
        const result = await sendQueuedEntries(localStorage, username.value, async request => {
            const response = await services.addTransaction(request);

            if (!response.data?.success || !response.data.result) {
                throw { response };
            }

            return response.data.result;
        });

        for (const { entry, transactionId, amount } of result.sent) {
            if (entry.goalId) {
                await linkGoal(entry.goalId, transactionId, amount);
            }
        }

        if (result.sent.length) {
            sentCount.value += result.sent.length;
            useTransactionsStore().invalidateAfterTransactionsAdded();
        }
    }

    // Asks once for what the entry form needs, so the service worker has a copy to use offline.
    async function prepareOfflineForm(): Promise<void> {
        if (prepared || isCurrentlyOffline() || !username.value || !navigator.serviceWorker) {
            return;
        }

        prepared = true;
        await navigator.serviceWorker.ready;
        await Promise.allSettled([
            services.getAllAccounts({ visibleOnly: false }),
            services.getAllTransactionCategories(),
            services.getAllTransactionTagGroups(),
            services.getAllTransactionTags(),
            services.getAllTransactionTemplates({ templateType: TemplateType.Normal.type })
        ]);
    }

    async function flush(): Promise<void> {
        refresh();
        prepareOfflineForm();

        if (sending.value || isCurrentlyOffline() || !entries.value.some(entry => entry.status === 'pending')) {
            return;
        }

        sending.value = true;

        try {
            // only one tab sends at a time where the browser can tell (secure contexts)
            if (navigator.locks) {
                await navigator.locks.request(OFFLINE_QUEUE_STORAGE_KEY, sendPending);
            } else {
                await sendPending();
            }
        } finally {
            sending.value = false;
            refresh();
        }
    }

    function retry(key: string): Promise<void> {
        updateQueuedEntry(localStorage, key, { status: 'pending', error: undefined, attemptedAt: undefined });
        return flush();
    }

    function discard(key: string): void {
        removeQueuedEntry(localStorage, key);
        refresh();
    }

    function dismissNotices(): void {
        sentCount.value = 0;
        goalLinkFailed.value = false;
    }

    function start(): void {
        if (started) {
            return;
        }

        started = true;
        window.addEventListener('online', () => flush());
        window.addEventListener('storage', () => refresh());
        document.addEventListener('visibilitychange', () => {
            if (document.visibilityState === 'visible') {
                flush();
            }
        });
        // also covers a server that was unreachable while the browser said it was online, and a new login
        window.setInterval(() => flush(), RETRY_INTERVAL_MILLISECONDS);
        flush();
    }

    return {
        // states
        entries,
        sending,
        sentCount,
        goalLinkFailed,
        // functions
        refresh,
        enqueue,
        isQueued,
        linkGoalLater,
        flush,
        retry,
        discard,
        dismissNotices,
        start
    };
});
