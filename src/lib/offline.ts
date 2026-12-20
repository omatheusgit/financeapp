import { reactive } from 'vue';

import { API_FROM_CACHE_HEADER, API_CACHE_TIME_HEADER } from '@/consts/cache.ts';

interface OfflineState {
    online: boolean;
    // unix milliseconds of the newest cache-served API response that was not replaced by a live one yet
    cachedAt: number | null;
}

const state = reactive<OfflineState>({
    online: typeof navigator === 'undefined' || navigator.onLine !== false,
    cachedAt: null
});

export function isBannerVisible(online: boolean, cachedAt: number | null): boolean {
    return !online || cachedAt !== null;
}

export function parseCacheTimeHeader(value: unknown): number | null {
    const time = Number(value);
    return Number.isFinite(time) && time > 0 ? time : null;
}

// Called from the axios response interceptor with the response headers of a successful GET.
export function trackApiResponseHeaders(headers: Record<string, unknown> | undefined): void {
    if (headers && headers[API_FROM_CACHE_HEADER]) {
        const time = parseCacheTimeHeader(headers[API_CACHE_TIME_HEADER]);

        if (time !== null && (state.cachedAt === null || time < state.cachedAt)) {
            // show the oldest data on screen, it is the one the user should be warned about
            state.cachedAt = time;
        } else if (time === null && state.cachedAt === null) {
            state.cachedAt = Date.now();
        }
    } else {
        state.cachedAt = null;
    }
}

export function initOfflineTracking(): void {
    window.addEventListener('online', () => {
        state.online = true;
    });
    window.addEventListener('offline', () => {
        state.online = false;
    });
}

export function useOfflineState(): OfflineState {
    return state;
}

export function isCurrentlyOffline(): boolean {
    return typeof navigator !== 'undefined' && navigator.onLine === false;
}

// Locale key under "error": stores translate response.data.errorMessage as `error.<errorMessage>`.
export const OFFLINE_WRITE_MESSAGE = 'No connection, the transaction was not saved';

// Rejection used for writes while offline. It must NOT set `processed` (views would skip their toast) and it
// has the same shape as an API error so stores and finance pages show the message instead of a generic one.
export function createOfflineWriteError(): { message: string, offline: true, response: { config: object, data: { errorMessage: string } } } {
    return {
        message: OFFLINE_WRITE_MESSAGE,
        offline: true,
        response: { config: {}, data: { errorMessage: OFFLINE_WRITE_MESSAGE } }
    };
}
