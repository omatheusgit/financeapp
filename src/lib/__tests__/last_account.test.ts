import { describe, expect, test } from 'vitest';

import { lastAccountId, rememberLastAccount } from '@/lib/last_account.ts';

describe('last account', () => {
    test('remembers the account even where storage is not available', () => {
        rememberLastAccount('42');

        expect(lastAccountId.value).toBe('42');
    });
});
