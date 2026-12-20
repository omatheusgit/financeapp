import { reactive } from 'vue';

export const INSTALL_PROMPT_DISMISSED_STORAGE_KEY = 'financeapp_install_prompt_dismissed_at';
export const INSTALL_PROMPT_DISMISS_DAYS = 30;

export type InstallPlatform = 'ios' | 'prompt' | 'none';

export function isInstallPromptDismissed(dismissedAt: number | null | undefined, now: number, days: number = INSTALL_PROMPT_DISMISS_DAYS): boolean {
    if (!dismissedAt || !Number.isFinite(dismissedAt)) {
        return false;
    }

    // a dismissal timestamp in the future (clock change) is treated as expired
    if (dismissedAt > now) {
        return false;
    }

    return now - dismissedAt < days * 24 * 60 * 60 * 1000;
}

export function getInstallPlatform(options: { isStandalone: boolean, isIOS: boolean, hasDeferredPrompt: boolean }): InstallPlatform {
    if (options.isStandalone) {
        return 'none';
    }

    if (options.isIOS) {
        return 'ios';
    }

    return options.hasDeferredPrompt ? 'prompt' : 'none';
}

export function shouldShowInstallPrompt(options: { isStandalone: boolean, isIOS: boolean, hasDeferredPrompt: boolean, dismissedAt: number | null | undefined, now: number }): boolean {
    if (getInstallPlatform(options) === 'none') {
        return false;
    }

    return !isInstallPromptDismissed(options.dismissedAt, options.now);
}

interface BeforeInstallPromptEvent extends Event {
    prompt(): Promise<void>;
    userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>;
}

const state = reactive<{ deferredPrompt: BeforeInstallPromptEvent | null, installed: boolean }>({
    deferredPrompt: null,
    installed: false
});

export function isStandaloneMode(): boolean {
    const nav = navigator as Navigator & { standalone?: boolean };
    return !!nav.standalone || (!!window.matchMedia && window.matchMedia('(display-mode: standalone)').matches);
}

export function isIOSDevice(): boolean {
    const nav = navigator as Navigator & { maxTouchPoints?: number };
    // iPadOS reports itself as a Mac with touch points
    return /iphone|ipad|ipod/i.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && (nav.maxTouchPoints ?? 0) > 1);
}

export function getInstallPromptDismissedAt(): number | null {
    try {
        const value = Number(localStorage.getItem(INSTALL_PROMPT_DISMISSED_STORAGE_KEY));
        return Number.isFinite(value) && value > 0 ? value : null;
    } catch {
        return null;
    }
}

export function dismissInstallPrompt(): void {
    try {
        localStorage.setItem(INSTALL_PROMPT_DISMISSED_STORAGE_KEY, Date.now().toString());
    } catch {
        // storage unavailable, the card will simply come back next time
    }
}

export function initInstallPromptCapture(): void {
    window.addEventListener('beforeinstallprompt', event => {
        event.preventDefault();
        state.deferredPrompt = event as BeforeInstallPromptEvent;
    });

    window.addEventListener('appinstalled', () => {
        state.deferredPrompt = null;
        state.installed = true;
    });
}

export function getInstallPlatformNow(): InstallPlatform {
    return getInstallPlatform({ isStandalone: isStandaloneMode() || state.installed, isIOS: isIOSDevice(), hasDeferredPrompt: !!state.deferredPrompt });
}

export function shouldShowInstallPromptNow(): boolean {
    return shouldShowInstallPrompt({
        isStandalone: isStandaloneMode() || state.installed,
        isIOS: isIOSDevice(),
        hasDeferredPrompt: !!state.deferredPrompt,
        dismissedAt: getInstallPromptDismissedAt(),
        now: Date.now()
    });
}

export function useInstallPromptState(): typeof state {
    return state;
}

export async function triggerInstallPrompt(): Promise<boolean> {
    const deferred = state.deferredPrompt;

    if (!deferred) {
        return false;
    }

    await deferred.prompt();
    const choice = await deferred.userChoice;
    state.deferredPrompt = null;
    return choice.outcome === 'accepted';
}
