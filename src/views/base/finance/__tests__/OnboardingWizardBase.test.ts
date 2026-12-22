import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';

import { useOnboardingWizard } from '@/views/base/finance/OnboardingWizardBase.ts';

// The stores read window.location and localStorage when they are loaded and the test environment is node
vi.hoisted(() => {
    const data = new Map<string, string>();
    const storage = {
        getItem: (key: string) => data.has(key) ? data.get(key) as string : null,
        setItem: (key: string, value: string) => { data.set(key, String(value)); },
        removeItem: (key: string) => { data.delete(key); },
        clear: () => { data.clear(); },
        key: (index: number) => Array.from(data.keys())[index] ?? null,
        get length() { return data.size; }
    };

    Object.assign(globalThis, {
        window: { location: { pathname: '/', origin: 'http://localhost', href: 'http://localhost/' }, localStorage: storage, sessionStorage: storage },
        localStorage: storage,
        sessionStorage: storage
    });
});

describe('onboarding wizard skip', () => {
    beforeEach(() => {
        localStorage.clear();
        setActivePinia(createPinia());
    });

    it('clears the error banner of the previous step and advances', () => {
        const wizard = useOnboardingWizard();
        wizard.errorText.value = 'could not save';

        wizard.skip();

        expect(wizard.errorText.value).toBe('');
        expect(wizard.stepIndex.value).toBe(1);
    });
});

describe('onboarding wizard back', () => {
    beforeEach(() => {
        localStorage.clear();
        setActivePinia(createPinia());
    });

    it('returns to the previous step and stops at the first one', () => {
        const wizard = useOnboardingWizard();
        wizard.skip();

        wizard.back();

        expect(wizard.stepIndex.value).toBe(0);
        expect(wizard.canGoBack.value).toBe(false);
        wizard.back();
        expect(wizard.stepIndex.value).toBe(0);
    });
});
