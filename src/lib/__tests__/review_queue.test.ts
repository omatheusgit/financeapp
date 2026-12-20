import { describe, expect, it } from 'vitest';

import {
    REVIEW_MAX_STORED_IDS,
    REVIEW_WINDOW_DAYS,
    confirmTransaction,
    getReviewStorageKey,
    getSwipeDecision,
    getSwipeThreshold,
    isReviewable,
    loadConfirmedIds,
    selectReviewQueue,
    undoConfirmTransaction
} from '@/lib/review_queue.ts';

const NOW = 1_800_000_000;
const DAY = 24 * 60 * 60;

function createStorage(initial: Record<string, string> = {}) {
    const data = new Map<string, string>(Object.entries(initial));
    return { getItem: (key: string) => data.has(key) ? data.get(key) as string : null, setItem: (key: string, value: string) => { data.set(key, value); } };
}

describe('selectReviewQueue', () => {
    const entries = [
        { id: 'old', type: 3, time: NOW - (REVIEW_WINDOW_DAYS + 1) * DAY },
        { id: 'edge', type: 3, time: NOW - REVIEW_WINDOW_DAYS * DAY },
        { id: 'income', type: 2, time: NOW - DAY },
        { id: 'transfer', type: 4, time: NOW - DAY },
        { id: 'balance', type: 1, time: NOW - DAY },
        { id: 'future', type: 3, time: NOW + 60 },
        { id: 'newest', type: 3, time: NOW - 60 }
    ];

    it('keeps income and expense of the last days, newest first', () => {
        expect(selectReviewQueue(entries, [], NOW).map(item => item.id)).toEqual([ 'newest', 'income', 'edge' ]);
    });

    it('drops confirmed entries', () => {
        expect(selectReviewQueue(entries, [ 'newest', 'edge' ], NOW).map(item => item.id)).toEqual([ 'income' ]);
    });

    it('is empty when nothing is recent', () => {
        expect(selectReviewQueue([ entries[0]! ], [], NOW)).toEqual([]);
    });

    it('does not change the given list', () => {
        const copy = [ ...entries ];
        selectReviewQueue(entries, [], NOW);
        expect(entries).toEqual(copy);
    });
});

describe('isReviewable', () => {
    it('rejects transfers and future entries', () => {
        expect(isReviewable({ id: '1', type: 4, time: NOW }, NOW)).toBe(false);
        expect(isReviewable({ id: '1', type: 3, time: NOW + 1 }, NOW)).toBe(false);
        expect(isReviewable({ id: '1', type: 3, time: NOW }, NOW)).toBe(true);
    });
});

describe('confirmed ids storage', () => {
    it('confirms and undoes per user', () => {
        const storage = createStorage();

        confirmTransaction(storage, 'ana', '1');
        confirmTransaction(storage, 'ana', '2');
        confirmTransaction(storage, 'bia', '9');
        expect(loadConfirmedIds(storage, 'ana')).toEqual([ '1', '2' ]);
        expect(loadConfirmedIds(storage, 'bia')).toEqual([ '9' ]);

        undoConfirmTransaction(storage, 'ana', '2');
        expect(loadConfirmedIds(storage, 'ana')).toEqual([ '1' ]);
    });

    it('does not store the same id twice', () => {
        const storage = createStorage();
        confirmTransaction(storage, 'ana', '1');
        confirmTransaction(storage, 'ana', '1');
        expect(loadConfirmedIds(storage, 'ana')).toEqual([ '1' ]);
    });

    it('keeps only the newest ids past the limit', () => {
        const storage = createStorage();

        for (let i = 0; i < REVIEW_MAX_STORED_IDS + 5; i++) {
            confirmTransaction(storage, 'ana', String(i));
        }

        const ids = loadConfirmedIds(storage, 'ana');
        expect(ids).toHaveLength(REVIEW_MAX_STORED_IDS);
        expect(ids[ids.length - 1]).toBe(String(REVIEW_MAX_STORED_IDS + 4));
        expect(ids).not.toContain('0');
    });

    it('survives broken or unavailable storage', () => {
        expect(loadConfirmedIds(createStorage({ [getReviewStorageKey('ana')]: '{not json' }), 'ana')).toEqual([]);
        expect(loadConfirmedIds(createStorage({ [getReviewStorageKey('ana')]: '{"a":1}' }), 'ana')).toEqual([]);
        expect(loadConfirmedIds(createStorage({ [getReviewStorageKey('ana')]: '[1,"2"]' }), 'ana')).toEqual([ '2' ]);

        const failing = { getItem: () => { throw new Error('denied'); }, setItem: () => { throw new Error('denied'); } };
        expect(loadConfirmedIds(failing, 'ana')).toEqual([]);
        expect(() => confirmTransaction(failing, 'ana', '1')).not.toThrow();
    });
});

describe('getSwipeDecision', () => {
    it('uses a quarter of the card width, at least 72 px', () => {
        expect(getSwipeThreshold(200)).toBe(72);
        expect(getSwipeThreshold(600)).toBe(150);
    });

    it('confirms on a right swipe, edits on a left swipe, ignores short drags', () => {
        expect(getSwipeDecision(150, 600)).toBe('confirm');
        expect(getSwipeDecision(-150, 600)).toBe('edit');
        expect(getSwipeDecision(149, 600)).toBeNull();
        expect(getSwipeDecision(-20, 300)).toBeNull();
        expect(getSwipeDecision(0, 300)).toBeNull();
    });
});
