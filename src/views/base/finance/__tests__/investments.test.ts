import { describe, expect, test, vi } from 'vitest';

// Fictitious data only.
const confirmInvestmentValue = vi.fn(() => Promise.resolve());
const accounts = [{ id: '10', name: 'Banco de teste', balance: 100000, currency: 'BRL', category: 2, isAsset: true }];

vi.mock('@/lib/services.ts', () => ({ default: { confirmInvestmentValue } }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({ allVisiblePlainAccounts: accounts, updateAccountListInvalidState: () => {} }) }));
vi.mock('@/stores/overview.ts', () => ({ useOverviewStore: () => ({ updateTransactionOverviewInvalidState: () => {} }) }));
vi.mock('@/stores/transaction.ts', () => ({ useTransactionsStore: () => ({ updateTransactionListInvalidState: () => {} }) }));

const { useInvestmentMoney } = await import('@/views/base/finance/investments/money.ts');
const { useInvestmentForm } = await import('@/views/base/finance/investments/form.ts');
const { useInvestmentList } = await import('@/views/base/finance/investments/list.ts');

const ui = {
    tt: (key: string) => key,
    formatCents: (cents: number) => `R$ ${cents}`,
    showToast: () => {},
    handleError: () => {},
    defaultCurrency: { value: 'BRL' }
} as unknown as Parameters<typeof useInvestmentForm>[0];

const holding = {
    accountId: '20', name: 'CDB exemplo', currency: 'BRL', type: 'cdb' as const, institution: '', indexer: 'none' as const, rateBp: 0,
    maturityDate: '', liquidity: 'daily' as const, quantityMicro: 0, invested: 100000, value: 100000, result: 0, investedKnown: true,
    valueUnixTime: 0, createdUnixTime: 0
};

describe('investment money', () => {
    test('says why an amount cannot be used', () => {
        const money = useInvestmentMoney(ui, () => {});

        money.open('redeem', holding);
        expect(money.title.value).toBe('investments.redeem');
        expect(money.errorText.value).toBe('');
        money.amountText.value = '2000';
        expect(money.errorText.value).toBe('investments.tooMuch');
        money.amountText.value = 'abc';
        expect(money.errorText.value).toBe('Type a valid amount');
        expect(money.others.value.map(account => account.name)).toEqual(['Banco de teste', 'investments.toOutside']);

        money.open('deposit', holding);
        money.amountText.value = '2000';
        expect(money.errorText.value).toBe('format.misc.savingsNotEnough');
        expect(money.others.value[1]).toEqual({ id: '0', name: 'investments.alreadyInvested' });
    });
});

describe('investment form', () => {
    test('names each step and offers where the money came from', () => {
        const form = useInvestmentForm(ui, () => {});

        form.open();
        expect(form.title.value).toBe('investments.how');
        form.chooseMode('amount');
        expect(form.title.value).toBe('investments.what');
        form.chooseType('treasury');
        expect(form.title.value).toBe('investments.add');
        expect(form.sources.value.map(source => source.id)).toEqual(['10', '0']);
        expect(form.indexerOptions.value.map(option => option.value)).toEqual(['none', 'selic', 'ipca_plus', 'fixed']);

        form.open(holding);
        expect(form.title.value).toBe('investments.editTitle');
    });
});

describe('investment list', () => {
    test('describes quotas only when there are some', () => {
        const list = useInvestmentList(ui);

        expect(list.describeQuantity(holding)).toBe('');
        expect(list.describeQuantity({ ...holding, type: 'fii', quantityMicro: 10000000 })).toBe('investments.quantityOf');
    });
});
