import { describe, expect, it } from 'vitest';
import { AUTO_LOCK_IDLE_MS, shouldAutoLock } from '@/lib/autolock_rule.ts';

describe('shouldAutoLock', () => {
    it('locks after the idle time when unlocked and lock is on', () => {
        expect(shouldAutoLock(0, AUTO_LOCK_IDLE_MS, true, true)).toBe(true);
    });

    it('does not lock before the idle time', () => {
        expect(shouldAutoLock(0, AUTO_LOCK_IDLE_MS - 1, true, true)).toBe(false);
    });

    it('does nothing when the lock is off or already locked', () => {
        expect(shouldAutoLock(0, AUTO_LOCK_IDLE_MS * 2, false, true)).toBe(false);
        expect(shouldAutoLock(0, AUTO_LOCK_IDLE_MS * 2, true, false)).toBe(false);
    });
});
