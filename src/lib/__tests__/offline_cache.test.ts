import { describe, expect, it } from 'vitest';

import { isCacheableApiRequest, isCacheableApiResponseStatus, shouldClearApiCacheForUser } from '@/lib/offline_cache.ts';

describe('isCacheableApiRequest', () => {
    it('allows read-only list endpoints', () => {
        expect(isCacheableApiRequest('GET', '/api/v1/accounts/list.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/transactions/list/by_month.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/installments/list.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/limits/status.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/networth/summary.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/investments/list.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/investments/evolution.json')).toBe(true);
        expect(isCacheableApiRequest('GET', '/api/v1/finance/investments/market.json')).toBe(true);
    });

    it('works under a sub path deployment', () => {
        expect(isCacheableApiRequest('GET', '/app/api/v1/transaction/tags/list.json')).toBe(true);
    });

    it('rejects non-GET methods', () => {
        expect(isCacheableApiRequest('POST', '/api/v1/accounts/list.json')).toBe(false);
        expect(isCacheableApiRequest('POST', '/api/v1/transactions/add.json')).toBe(false);
    });

    it('rejects auth, token, 2fa, logout and session endpoints', () => {
        expect(isCacheableApiRequest('GET', '/api/logout.json')).toBe(false);
        expect(isCacheableApiRequest('GET', '/api/v1/tokens/list.json')).toBe(false);
        expect(isCacheableApiRequest('GET', '/api/v1/users/2fa/status.json')).toBe(false);
        expect(isCacheableApiRequest('GET', '/api/v1/users/external_auth/list.json')).toBe(false);
        expect(isCacheableApiRequest('GET', '/api/v1/data/export.csv')).toBe(false);
    });

    it('rejects endpoints outside the allowlist and non-API paths', () => {
        expect(isCacheableApiRequest('GET', '/api/v1/systems/version.json')).toBe(false);
        expect(isCacheableApiRequest('GET', '/mobile/index.html')).toBe(false);
        expect(isCacheableApiRequest('GET', '/api/v1/accounts/list.json.evil')).toBe(false);
    });
});

describe('isCacheableApiResponseStatus', () => {
    it('only accepts 200', () => {
        expect(isCacheableApiResponseStatus(200)).toBe(true);
        expect(isCacheableApiResponseStatus(401)).toBe(false);
        expect(isCacheableApiResponseStatus(500)).toBe(false);
        expect(isCacheableApiResponseStatus(204)).toBe(false);
    });
});

describe('shouldClearApiCacheForUser', () => {
    it('clears only when a different user logs in', () => {
        expect(shouldClearApiCacheForUser('ana', 'bruno')).toBe(true);
        expect(shouldClearApiCacheForUser('ana', 'ana')).toBe(false);
        expect(shouldClearApiCacheForUser(null, 'ana')).toBe(false);
        expect(shouldClearApiCacheForUser('ana', null)).toBe(false);
    });
});
