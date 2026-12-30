import { beforeEach, describe, expect, test, vi } from 'vitest';
import { reactive } from 'vue';

// Fictitious data only.
const addLoan = vi.fn<(req: Record<string, unknown>, key: string) => Promise<unknown>>();
const offline = reactive({ online: true });
const invalidated = vi.fn();

vi.mock('@/lib/services.ts', () => ({ default: { addLoan } }));
vi.mock('@/lib/offline.ts', () => ({ useOfflineState: () => offline }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({
    allAccountsMap: { real: { currency: 'BRL' }, dollar: { currency: 'USD' } },
    updateAccountListInvalidState: invalidated
}) }));
vi.mock('@/stores/user.ts', () => ({ useUserStore: () => ({ currentUserDefaultCurrency: 'BRL' }) }));
vi.mock('@/stores/transaction.ts', () => ({ useTransactionsStore: () => ({ updateTransactionListInvalidState: invalidated }) }));
vi.mock('@/stores/overview.ts', () => ({ useOverviewStore: () => ({ updateTransactionOverviewInvalidState: invalidated }) }));
vi.mock('@/stores/statistics.ts', () => ({ useStatisticsStore: () => ({ updateTransactionStatisticsInvalidState: invalidated }) }));

const { useFiadoMark } = await import('@/views/base/finance/loans/fiadoMark.ts');

function mark(entry = { eligible: true, accountId: 'real' }) {
    const notify = vi.fn<(message: string) => void>();
    return { ...useFiadoMark(() => entry, notify), notify };
}

describe('"É fiado" on the entry forms', () => {
    beforeEach(() => {
        offline.online = true;
        addLoan.mockReset();
        invalidated.mockReset();
    });

    test('is offered only for an account in the default currency', () => {
        expect(mark().available.value).toBe(true);

        const foreign = mark({ eligible: true, accountId: 'dollar' });
        foreign.marked.value = true;

        expect(foreign.available.value).toBe(false);
        expect(foreign.take()).toBeNull();
    });

    test('keeps what was marked when the connection drops before saving, and only once', () => {
        const { marked, person, available, take } = mark();
        marked.value = true;
        person.value = '  Pessoa A  ';
        offline.online = false;

        expect(available.value).toBe(false);
        expect(take()).toEqual({ person: 'Pessoa A' });
        expect(take()).toBeNull();
        expect(marked.value).toBe(false);
        expect(person.value).toBe('');
    });

    test('cuts the description to what a loan accepts', async () => {
        addLoan.mockResolvedValue({ data: { success: true } });
        const { record, notify } = mark();

        await record({ person: 'Pessoa A' }, { sourceTransactionId: '1' }, 1000, 'a'.repeat(201));

        expect(addLoan.mock.calls[0]![0]).toMatchObject({ sourceTransactionId: '1', principalAmount: 1000, person: 'Pessoa A', description: 'a'.repeat(200) });
        expect(invalidated).toHaveBeenCalledTimes(4);
        expect(notify).not.toHaveBeenCalled();
    });

    test('tells the person when the record was not created', async () => {
        const { record, notify } = mark();

        addLoan.mockResolvedValueOnce({ data: { success: false } });
        await record({ person: '' }, { sourcePlanId: '2' }, 1000, '');
        addLoan.mockRejectedValueOnce(new Error('offline'));
        await record({ person: '' }, { sourcePlanId: '2' }, 1000, '');

        expect(notify.mock.calls).toEqual([['fiadoMark.failed'], ['fiadoMark.failed']]);
        expect(invalidated).not.toHaveBeenCalled();
    });
});
