// The full screen celebration is only for the first entry, or the first paid bill, of the day.
export type CelebrationDayKind = 'expense' | 'bill';

const KEY_PREFIX = 'ebk_celebrated_';

// True once per day and kind; it also marks the day as celebrated.
export function takeFirstCelebrationOfDay(kind: CelebrationDayKind, storage: Pick<Storage, 'getItem' | 'setItem'> = localStorage, now: Date = new Date()): boolean {
    const today = `${now.getFullYear()}-${now.getMonth() + 1}-${now.getDate()}`;

    try {
        if (storage.getItem(KEY_PREFIX + kind) === today) {
            return false;
        }

        storage.setItem(KEY_PREFIX + kind, today);
        return true;
    } catch {
        return false; // without storage, stay with the short card
    }
}
