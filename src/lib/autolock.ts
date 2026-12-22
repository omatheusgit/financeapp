// Locks the app again after the screen has been idle (issue #189). Only runs when the
// application lock is on: it drops the session token (the same state as a fresh tab), and the
// router then sends the user to the unlock page. No setting and no screen of its own.
import { shouldAutoLock } from './autolock_rule.ts';
import { isEnableApplicationLock } from './settings.ts';
import { clearCurrentSessionToken, isUserUnlocked } from './userstate.ts';

const CHECK_EVERY_MS = 15 * 1000;
const ACTIVITY_THROTTLE_MS = 1000;
const ACTIVITY_EVENTS = ['pointerdown', 'keydown', 'touchstart', 'wheel'];

export function startAutoLock(): void {
    let lastActivity = Date.now();

    const markActivity = (): void => {
        const now = Date.now();

        if (now - lastActivity >= ACTIVITY_THROTTLE_MS) {
            lastActivity = now;
        }
    };

    const check = (): void => {
        if (shouldAutoLock(lastActivity, Date.now(), isEnableApplicationLock(), isUserUnlocked())) {
            clearCurrentSessionToken();
            location.reload();
        }
    };

    for (const name of ACTIVITY_EVENTS) {
        window.addEventListener(name, markActivity, { passive: true, capture: true });
    }

    // a phone that slept comes back with a stale timer: check as soon as the page is visible again
    document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') {
            check();
        }
    });

    window.setInterval(check, CHECK_EVERY_MS);
}
