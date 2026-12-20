import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';

import { SW_API_CACHE_NAME } from '@/consts/cache.ts';

describe('clearAllUserCaches', () => {
    const deleted: string[] = [];

    beforeEach(() => {
        deleted.length = 0;
        vi.stubGlobal('navigator', {});
        vi.stubGlobal('window', {
            location: { pathname: '/', href: 'http://localhost/', origin: 'http://localhost' },
            caches: {
                keys: () => Promise.resolve([]),
                delete: (name: string) => { deleted.push(name); return Promise.resolve(true); }
            }
        });
    });

    afterEach(() => {
        vi.unstubAllGlobals();
    });

    test('also deletes the offline API cache', async () => {
        const { clearAllUserCaches } = await import('../cache.ts');

        await clearAllUserCaches().catch(() => undefined);

        expect(deleted).toContain(SW_API_CACHE_NAME);
    });
});
