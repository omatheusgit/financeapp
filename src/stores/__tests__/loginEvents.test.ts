import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';

import { useLoginEventsStore } from '@/stores/loginEvents.ts';

import services from '@/lib/services.ts';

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

const EVENT = { id: '1', tokenId: '1', clientIp: '203.0.113.10', userAgent: 'x', isNewDevice: true, acknowledged: false, createdUnixTime: 1800000000, device: 'Chrome em Windows' };

describe('login events store', () => {
    beforeEach(() => {
        localStorage.clear();
        localStorage.setItem('ebk_user_token', 'token');
        setActivePinia(createPinia());
        vi.restoreAllMocks();
    });

    it('does not call the API without a token (it would reload the login page forever)', async () => {
        localStorage.removeItem('ebk_user_token');
        const store = useLoginEventsStore();
        const spy = vi.spyOn(services, 'getLoginEvents');

        await store.loadLoginEvents();

        expect(spy).not.toHaveBeenCalled();
        expect(store.events).toEqual([]);
    });

    it('exposes the newest unacknowledged new-device login', async () => {
        const store = useLoginEventsStore();
        vi.spyOn(services, 'getLoginEvents').mockResolvedValue({ data: { success: true, result: [{ ...EVENT, id: '2', isNewDevice: false }, EVENT] } } as never);

        await store.loadLoginEvents();

        expect(store.pendingNewDeviceEvent?.id).toBe('1');
    });

    it('has no pending event when the new login was acknowledged', async () => {
        const store = useLoginEventsStore();
        vi.spyOn(services, 'getLoginEvents').mockResolvedValue({ data: { success: true, result: [{ ...EVENT, acknowledged: true }] } } as never);

        await store.loadLoginEvents();

        expect(store.pendingNewDeviceEvent).toBeNull();
    });

    it('acknowledges and clears the banner', async () => {
        const store = useLoginEventsStore();
        vi.spyOn(services, 'getLoginEvents').mockResolvedValue({ data: { success: true, result: [EVENT] } } as never);
        const ack = vi.spyOn(services, 'acknowledgeLoginEvents').mockResolvedValue({ data: { success: true, result: true } } as never);

        await store.loadLoginEvents();
        await store.acknowledgeLoginEvents();

        expect(ack).toHaveBeenCalledOnce();
        expect(store.pendingNewDeviceEvent).toBeNull();
    });

    it('keeps the banner and does not throw when the request fails', async () => {
        const store = useLoginEventsStore();
        vi.spyOn(services, 'getLoginEvents').mockResolvedValue({ data: { success: true, result: [EVENT] } } as never);
        vi.spyOn(services, 'acknowledgeLoginEvents').mockRejectedValue(new Error('offline'));

        await store.loadLoginEvents();
        await store.acknowledgeLoginEvents();

        expect(store.pendingNewDeviceEvent?.id).toBe('1');
    });

    it('survives a failed load', async () => {
        const store = useLoginEventsStore();
        vi.spyOn(services, 'getLoginEvents').mockRejectedValue(new Error('offline'));

        await store.loadLoginEvents();

        expect(store.pendingNewDeviceEvent).toBeNull();
    });
});
