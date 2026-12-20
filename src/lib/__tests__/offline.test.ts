import { describe, expect, test } from 'vitest';

import { createOfflineWriteError, OFFLINE_WRITE_MESSAGE } from '../offline.ts';

describe('createOfflineWriteError', () => {
    test('carries the message and is not marked as processed, so views still show their toast', () => {
        const error = createOfflineWriteError();

        expect(error.message).toBe(OFFLINE_WRITE_MESSAGE);
        expect(error.offline).toBe(true);
        expect(error.response.data.errorMessage).toBe(OFFLINE_WRITE_MESSAGE);
        expect(error.response.config).toEqual({});
        expect('processed' in (error as object)).toBe(false);
    });
});
