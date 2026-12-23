// Entries recorded without a connection (issue #165). Each one is kept in this browser until the
// server answers for it. The entry key is sent as Idempotency-Key, so a resend never duplicates.
// No Vue, axios or store imports here, so the rules can be unit tested in node.
import type { TransactionCreateRequest } from '@/models/transaction.ts';

export const OFFLINE_QUEUE_STORAGE_KEY = 'financeapp_offline_queue';

// The server forgets an idempotency key after 30 days. An entry whose send was attempted
// longer ago than this may already be saved, so it is not resent without the user asking.
export const RESEND_LIMIT_MILLISECONDS = 29 * 24 * 60 * 60 * 1000;

export const MAYBE_SENT_MESSAGE = 'This entry may already have been saved. Check your transactions before sending it again';

export interface QueuedEntryError {
    errorCode?: number;
    errorMessage: string;
}

export interface QueuedEntry {
    key: string;
    username: string;
    request: TransactionCreateRequest;
    createdAt: number;
    status: 'pending' | 'rejected';
    goalId?: string;
    attemptedAt?: number;
    error?: QueuedEntryError;
}

export type SendFailure =
    'network' // the server was not reached (or its answer was lost): stop and try later
    | 'retry' // the server failed: keep the entry, go on with the others
    | 'auth' // the session ended: stop until the user logs in again
    | 'rejected'; // the server refused this entry: only the user can decide what to do

interface ApiFailure {
    offline?: boolean;
    processed?: boolean;
    canceled?: boolean;
    response?: { status?: number, data?: { errorCode?: number, errorMessage?: string } };
}

export function classifySendFailure(error: unknown): SendFailure {
    const failure = (error || {}) as ApiFailure;

    if (failure.processed) {
        return 'auth';
    }

    const status = failure.response?.status;

    // no status: the request never got an HTTP answer (offline, server unreachable, timeout)
    if (failure.offline || (!failure.canceled && !status) || status === 502 || status === 503 || status === 504) {
        return 'network';
    }

    const errorCode = failure.response?.data?.errorCode;

    if (status === 401 || (errorCode && Math.floor(errorCode / 1000) === 202)) {
        return 'auth';
    }

    // only an answer from the app itself (with an error code) refuses an entry, never a proxy page
    if (errorCode && status && status >= 400 && status < 500 && status !== 408 && status !== 429) {
        return 'rejected';
    }

    return 'retry';
}

export function readQueue(storage: Pick<Storage, 'getItem'>): QueuedEntry[] {
    try {
        const value = JSON.parse(storage.getItem(OFFLINE_QUEUE_STORAGE_KEY) || '[]');
        return Array.isArray(value) ? value.filter(entry => entry && entry.key && entry.request) : [];
    } catch {
        return [];
    }
}

function writeQueue(storage: Pick<Storage, 'setItem'>, entries: QueuedEntry[]): void {
    storage.setItem(OFFLINE_QUEUE_STORAGE_KEY, JSON.stringify(entries));
}

// Adds the entry, replacing one with the same key. Throws when the browser refuses to store it.
export function putQueuedEntry(storage: Pick<Storage, 'getItem' | 'setItem'>, entry: QueuedEntry): void {
    const entries = readQueue(storage);
    const index = entries.findIndex(item => item.key === entry.key);

    if (index >= 0) {
        entries[index] = entry;
    } else {
        entries.push(entry);
    }

    writeQueue(storage, entries);
}

// Changes an entry that is still queued; one removed meanwhile (by another tab) stays removed.
export function updateQueuedEntry(storage: Pick<Storage, 'getItem' | 'setItem'>, key: string, changes: Partial<QueuedEntry>): void {
    writeQueue(storage, readQueue(storage).map(item => item.key === key ? { ...item, ...changes } : item));
}

export function removeQueuedEntry(storage: Pick<Storage, 'getItem' | 'setItem'>, key: string): void {
    writeQueue(storage, readQueue(storage).filter(item => item.key !== key));
}

export interface SendResult {
    sent: { entry: QueuedEntry, transactionId: string, amount: number }[];
}

// Sends the user's pending entries, oldest first.
export async function sendQueuedEntries(
    storage: Pick<Storage, 'getItem' | 'setItem'>,
    username: string,
    send: (request: TransactionCreateRequest) => Promise<{ id: string, sourceAmount: number }>,
    now: () => number = Date.now
): Promise<SendResult> {
    const result: SendResult = { sent: [] };
    const keys = readQueue(storage)
        .filter(entry => entry.username === username && entry.status === 'pending')
        .sort((a, b) => a.createdAt - b.createdAt)
        .map(entry => entry.key);

    for (const key of keys) {
        const entry = readQueue(storage).find(item => item.key === key);

        if (!entry || entry.status !== 'pending') {
            continue;
        }

        if (entry.attemptedAt && now() - entry.attemptedAt > RESEND_LIMIT_MILLISECONDS) {
            updateQueuedEntry(storage, key, { status: 'rejected', attemptedAt: undefined, error: { errorMessage: MAYBE_SENT_MESSAGE } });
            continue;
        }

        updateQueuedEntry(storage, key, { attemptedAt: entry.attemptedAt ?? now() });

        try {
            const transaction = await send(entry.request);
            removeQueuedEntry(storage, key);
            result.sent.push({ entry, transactionId: transaction.id, amount: transaction.sourceAmount });
        } catch (error) {
            const failure = classifySendFailure(error);

            if (failure === 'network' || failure === 'auth') {
                break;
            }

            const data = (error as ApiFailure).response?.data;
            updateQueuedEntry(storage, key, {
                status: failure === 'rejected' ? 'rejected' : 'pending',
                error: { errorCode: data?.errorCode, errorMessage: data?.errorMessage || 'Unable to add transaction' }
            });
        }
    }

    return result;
}

export function isServerUnreachable(error: unknown): boolean {
    return classifySendFailure(error) === 'network';
}
