export const AUTO_LOCK_IDLE_MS = 5 * 60 * 1000;

export function shouldAutoLock(lastActivity: number, now: number, lockEnabled: boolean, unlocked: boolean, idleMs: number = AUTO_LOCK_IDLE_MS): boolean {
    return lockEnabled && unlocked && now - lastActivity >= idleMs;
}
