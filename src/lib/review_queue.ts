// Pure helpers of the swipe review queue (issue #186). Kept directly under src/lib so vite.config.ts puts it in the
// shared 'common' chunk with views/base.
//
// What "needs review" means. The API has no review flag and no creation time, and a category cannot be told apart
// as "uncategorized" (the "Other" categories are ordinary rows the user can rename or delete). So, without backend
// changes, an entry needs review when it is an income or expense dated in the last REVIEW_WINDOW_DAYS days, up to
// now, and the user has not confirmed it yet. Confirmations live in localStorage, per username, because session
// tokens are opaque and carry no user id (same approach as the onboarding wizard).

export const REVIEW_WINDOW_DAYS = 7;
export const REVIEW_STORAGE_KEY_PREFIX: string = 'financeapp_review_confirmed_';
/** Oldest confirmations are dropped past this size so the storage cannot grow without bound. */
export const REVIEW_MAX_STORED_IDS = 500;

const INCOME_TYPE = 2;
const EXPENSE_TYPE = 3;
const SECONDS_PER_DAY = 24 * 60 * 60;

export interface ReviewCandidate {
    readonly id: string;
    /** Transaction type: 2 income, 3 expense (as in TransactionType). */
    readonly type: number;
    /** Unix time in seconds. */
    readonly time: number;
}

export type ReviewStorage = Pick<Storage, 'getItem' | 'setItem'>;

export function getReviewStorageKey(userKey: string): string {
    return `${REVIEW_STORAGE_KEY_PREFIX}${userKey}`;
}

/** Confirmed ids, oldest first. Never throws: unreadable storage means nothing was confirmed. */
export function loadConfirmedIds(storage: Pick<Storage, 'getItem'>, userKey: string): string[] {
    try {
        const parsed: unknown = JSON.parse(storage.getItem(getReviewStorageKey(userKey)) || '[]');
        return Array.isArray(parsed) ? parsed.filter((id): id is string => typeof id === 'string') : [];
    } catch {
        return [];
    }
}

function saveConfirmedIds(storage: ReviewStorage, userKey: string, ids: string[]): void {
    try {
        storage.setItem(getReviewStorageKey(userKey), JSON.stringify(ids.slice(-REVIEW_MAX_STORED_IDS)));
    } catch {
        // Storage can be unavailable (private mode); the entry then shows again next time, which is harmless.
    }
}

export function confirmTransaction(storage: ReviewStorage, userKey: string, id: string): void {
    const ids = loadConfirmedIds(storage, userKey).filter(item => item !== id);
    ids.push(id);
    saveConfirmedIds(storage, userKey, ids);
}

export function undoConfirmTransaction(storage: ReviewStorage, userKey: string, id: string): void {
    saveConfirmedIds(storage, userKey, loadConfirmedIds(storage, userKey).filter(item => item !== id));
}

export function isReviewable(candidate: ReviewCandidate, nowUnixTime: number): boolean {
    if (candidate.type !== INCOME_TYPE && candidate.type !== EXPENSE_TYPE) {
        return false;
    }

    return candidate.time <= nowUnixTime && candidate.time >= nowUnixTime - REVIEW_WINDOW_DAYS * SECONDS_PER_DAY;
}

/** Entries to review, newest first. */
export function selectReviewQueue<T extends ReviewCandidate>(transactions: T[], confirmedIds: string[], nowUnixTime: number): T[] {
    const confirmed = new Set(confirmedIds);

    return transactions
        .filter(item => isReviewable(item, nowUnixTime) && !confirmed.has(item.id))
        .sort((a, b) => b.time - a.time || b.id.localeCompare(a.id));
}

export type SwipeDecision = 'confirm' | 'edit' | null;

/** Distance a card must travel to count as a swipe: a quarter of its width, at least 72 px. */
export function getSwipeThreshold(cardWidth: number): number {
    return Math.max(72, cardWidth * 0.25);
}

/** Right swipe confirms, left swipe edits, a short drag does nothing. */
export function getSwipeDecision(deltaX: number, cardWidth: number): SwipeDecision {
    const threshold = getSwipeThreshold(cardWidth);

    if (deltaX >= threshold) {
        return 'confirm';
    }

    return deltaX <= -threshold ? 'edit' : null;
}
