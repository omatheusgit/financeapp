import { describe, expect, it } from 'vitest';

import { isInstallPromptDismissed, getInstallPlatform, shouldShowInstallPrompt } from '@/lib/install_prompt.ts';
import { isBannerVisible, parseCacheTimeHeader } from '@/lib/offline.ts';

const DAY = 24 * 60 * 60 * 1000;
const NOW = 1_800_000_000_000;

describe('isInstallPromptDismissed', () => {
    it('is not dismissed without a timestamp', () => {
        expect(isInstallPromptDismissed(null, NOW)).toBe(false);
        expect(isInstallPromptDismissed(undefined, NOW)).toBe(false);
    });

    it('stays dismissed for 30 days', () => {
        expect(isInstallPromptDismissed(NOW - 29 * DAY, NOW)).toBe(true);
        expect(isInstallPromptDismissed(NOW - 30 * DAY, NOW)).toBe(false);
        expect(isInstallPromptDismissed(NOW - 31 * DAY, NOW)).toBe(false);
    });

    it('ignores a timestamp in the future', () => {
        expect(isInstallPromptDismissed(NOW + DAY, NOW)).toBe(false);
    });
});

describe('getInstallPlatform', () => {
    it('is none when already standalone', () => {
        expect(getInstallPlatform({ isStandalone: true, isIOS: true, hasDeferredPrompt: true })).toBe('none');
    });

    it('is ios on iOS even without beforeinstallprompt', () => {
        expect(getInstallPlatform({ isStandalone: false, isIOS: true, hasDeferredPrompt: false })).toBe('ios');
    });

    it('needs the deferred prompt elsewhere', () => {
        expect(getInstallPlatform({ isStandalone: false, isIOS: false, hasDeferredPrompt: true })).toBe('prompt');
        expect(getInstallPlatform({ isStandalone: false, isIOS: false, hasDeferredPrompt: false })).toBe('none');
    });
});

describe('shouldShowInstallPrompt', () => {
    const base = { isStandalone: false, isIOS: true, hasDeferredPrompt: false, dismissedAt: null, now: NOW };

    it('shows on iOS Safari when not installed and not dismissed', () => {
        expect(shouldShowInstallPrompt(base)).toBe(true);
    });

    it('hides when dismissed recently, shows again after expiry', () => {
        expect(shouldShowInstallPrompt({ ...base, dismissedAt: NOW - DAY })).toBe(false);
        expect(shouldShowInstallPrompt({ ...base, dismissedAt: NOW - 31 * DAY })).toBe(true);
    });

    it('hides in standalone mode', () => {
        expect(shouldShowInstallPrompt({ ...base, isStandalone: true })).toBe(false);
    });
});

describe('offline banner helpers', () => {
    it('is visible when offline or when showing cached data', () => {
        expect(isBannerVisible(false, null)).toBe(true);
        expect(isBannerVisible(true, 123)).toBe(true);
        expect(isBannerVisible(true, null)).toBe(false);
    });

    it('parses the cache time header', () => {
        expect(parseCacheTimeHeader('1700000000000')).toBe(1700000000000);
        expect(parseCacheTimeHeader('abc')).toBeNull();
        expect(parseCacheTimeHeader(undefined)).toBeNull();
    });
});
