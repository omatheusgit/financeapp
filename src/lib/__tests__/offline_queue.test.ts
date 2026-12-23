import { describe, expect, it } from 'vitest';

import {
    type QueuedEntry,
    MAYBE_SENT_MESSAGE,
    RESEND_LIMIT_MILLISECONDS,
    classifySendFailure,
    putQueuedEntry,
    readQueue,
    removeQueuedEntry,
    sendQueuedEntries
} from '../offline_queue.ts';
import type { TransactionCreateRequest } from '@/models/transaction.ts';

function memoryStorage() {
    const data = new Map<string, string>();
    return { getItem: (key: string) => data.get(key) ?? null, setItem: (key: string, value: string) => void data.set(key, value) };
}

function entry(key: string, changes: Partial<QueuedEntry> = {}): QueuedEntry {
    return { key, username: 'ana', request: { clientSessionId: key, sourceAmount: 100 } as TransactionCreateRequest, createdAt: 1, status: 'pending', ...changes };
}

const refused = { response: { status: 400, data: { errorCode: 205001, errorMessage: 'account id is invalid' } } };
const saved = async (request: TransactionCreateRequest) => ({ id: request.clientSessionId, sourceAmount: request.sourceAmount });

describe('classifySendFailure', () => {
    it('keeps the entry to send later when the server gave no usable answer', () => {
        expect(classifySendFailure({ offline: true, response: {} })).toBe('network');
        expect(classifySendFailure(new Error('Network Error'))).toBe('network');
        expect(classifySendFailure({ response: { status: 502 } })).toBe('network');
        expect(classifySendFailure({ response: { status: 500, data: { errorCode: 100000 } } })).toBe('retry');
        expect(classifySendFailure({ response: { status: 404 } })).toBe('retry');
        expect(classifySendFailure({ response: { status: 429, data: { errorCode: 1 } } })).toBe('retry');
    });

    it('stops when the session ended and refuses only on an answer of the app', () => {
        expect(classifySendFailure({ processed: true })).toBe('auth');
        expect(classifySendFailure({ response: { status: 400, data: { errorCode: 202003 } } })).toBe('auth');
        expect(classifySendFailure(refused)).toBe('rejected');
    });
});

describe('sendQueuedEntries', () => {
    it('sends the entries of the user oldest first and removes them', async () => {
        const storage = memoryStorage();
        putQueuedEntry(storage, entry('new', { createdAt: 2 }));
        putQueuedEntry(storage, entry('old'));
        putQueuedEntry(storage, entry('other', { username: 'bia' }));

        const result = await sendQueuedEntries(storage, 'ana', saved);

        expect(result.sent.map(item => item.transactionId)).toEqual(['old', 'new']);
        expect(readQueue(storage).map(item => item.key)).toEqual(['other']);
    });

    it('keeps everything, with the same key, while the server is unreachable', async () => {
        const storage = memoryStorage();
        const tried: string[] = [];
        putQueuedEntry(storage, entry('a'));
        putQueuedEntry(storage, entry('b', { createdAt: 2 }));

        await sendQueuedEntries(storage, 'ana', async request => {
            tried.push(request.clientSessionId);
            throw new Error('Network Error');
        });

        expect(tried).toEqual(['a']);
        expect(readQueue(storage).map(item => [item.key, item.status, item.request.clientSessionId])).toEqual([['a', 'pending', 'a'], ['b', 'pending', 'b']]);
    });

    it('never drops a refused entry and goes on with the next one', async () => {
        const storage = memoryStorage();
        putQueuedEntry(storage, entry('bad'));
        putQueuedEntry(storage, entry('good', { createdAt: 2 }));

        await sendQueuedEntries(storage, 'ana', request => request.clientSessionId === 'bad' ? Promise.reject(refused) : saved(request));

        expect(readQueue(storage)).toMatchObject([{ key: 'bad', status: 'rejected', error: { errorMessage: 'account id is invalid' } }]);
    });

    it('asks the user before resending an entry the server may have forgotten', async () => {
        const storage = memoryStorage();
        putQueuedEntry(storage, entry('a', { attemptedAt: 1 }));

        await sendQueuedEntries(storage, 'ana', saved, () => RESEND_LIMIT_MILLISECONDS + 2);

        expect(readQueue(storage)).toMatchObject([{ status: 'rejected', error: { errorMessage: MAYBE_SENT_MESSAGE } }]);
    });

    it('does not restore an entry discarded while it was being sent', async () => {
        const storage = memoryStorage();
        putQueuedEntry(storage, entry('a'));

        await sendQueuedEntries(storage, 'ana', async () => {
            removeQueuedEntry(storage, 'a');
            throw refused;
        });

        expect(readQueue(storage)).toEqual([]);
    });
});
