import { describe, expect, test, vi } from 'vitest';

// Fictitious data only.
const confirmInvestmentValue = vi.fn(() => Promise.resolve());
const depositInvestment = vi.fn(() => Promise.resolve());
const redeemInvestment = vi.fn(() => Promise.resolve());
const accounts = [{ id: '10', name: 'Banco de teste', balance: 100000, currency: 'BRL', category: 2, isAsset: true }];

vi.mock('@/lib/services.ts', () => ({ default: { confirmInvestmentValue, depositInvestment, redeemInvestment } }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({ allVisiblePlainAccounts: accounts, updateAccountListInvalidState: () => {} }) }));
vi.mock('@/stores/overview.ts', () => ({ useOverviewStore: () => ({ updateTransactionOverviewInvalidState: () => {} }) }));
vi.mock('@/stores/transaction.ts', () => ({ useTransactionsStore: () => ({ updateTransactionListInvalidState: () => {} }) }));

const { useInvestmentMoney } = await import('@/views/base/finance/investments/money.ts');
const { useInvestmentForm } = await import('@/views/base/finance/investments/form.ts');
const { useInvestmentList } = await import('@/views/base/finance/investments/list.ts');
const { useDividendForm } = await import('@/views/base/finance/investments/dividends.ts');

const ui = {
    tt: (key: string) => key,
    formatCents: (cents: number) => `R$ ${cents}`,
    showToast: () => {},
    handleError: () => {},
    defaultCurrency: { value: 'BRL' }
} as unknown as Parameters<typeof useInvestmentForm>[0];

const holding = {
    accountId: '20', name: 'CDB exemplo', currency: 'BRL', type: 'cdb' as const, institution: '', indexer: 'none' as const, rateBp: 0,
    maturityDate: '', liquidity: 'daily' as const, quantityMicro: 0, averagePrice: 0, invested: 100000, value: 100000, result: 0, investedKnown: true,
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

const fii = { ...holding, type: 'fii' as const, quantityMicro: 10000000, averagePrice: 10000 };

describe('quotas of a FII or ETF', () => {
    test('a purchase is quantity times price plus fees', () => {
        const money = useInvestmentMoney(ui, () => {}, { quotas: true });

        money.open('deposit', fii);
        money.otherAccountId.value = '0';
        expect(money.trade.value).toBe(true);
        expect(money.canSubmit.value).toBe(false);
        money.quantityText.value = '2,5';
        money.priceText.value = '10,01';
        money.feesText.value = '0,50';
        // 2.5 x 10.01 = 25.025, rounded half up, plus the fees
        expect(money.total.value).toBe(2553);
        money.submit();
        expect(depositInvestment).toHaveBeenCalledWith(expect.objectContaining({ amount: 2553, quantityMicro: 2500000 }), expect.any(String));
    });

    test('a sale is limited by the quotas held, not by the noted value', () => {
        const money = useInvestmentMoney(ui, () => {}, { quotas: true });

        money.open('redeem', fii);
        money.quantityText.value = '11';
        money.priceText.value = '100';
        expect(money.quantityErrorText.value).toBe('investments.tooManyQuotas');
        expect(money.canSubmit.value).toBe(false);
        money.quantityText.value = '10';
        money.priceText.value = '5000';
        expect(money.errorText.value).toBe('');
        money.submit();
        expect(redeemInvestment).toHaveBeenCalledWith(expect.objectContaining({ amount: 5000000, quantityMicro: 10000000 }), expect.any(String));
    });

    test('without the quantity, or on the phone, only the amount is asked', () => {
        const unknown = useInvestmentMoney(ui, () => {}, { quotas: true });

        unknown.open('deposit', { ...fii, quantityMicro: 0 });
        expect(unknown.unknownQuantity.value).toBe(true);
        expect(unknown.trade.value).toBe(false);

        const phone = useInvestmentMoney(ui, () => {});

        phone.open('redeem', fii);
        expect(phone.trade.value).toBe(false);
    });

    test('the price of today gives the value, and a typed value replaces it', () => {
        const money = useInvestmentMoney(ui, () => {}, { quotas: true });

        money.open('value', fii);
        money.setPrice('123,45');
        expect(money.amountText.value).toBe('1234,50');
        money.setPrice('');
        expect(money.amountText.value).toBe('1000,00');
        money.setPrice('1');
        money.setAmount('999');
        expect(money.priceText.value).toBe('');
        expect(money.amount.value).toBe(99900);
    });

    test('the form fills the total from quantity and price', () => {
        const form = useInvestmentForm(ui, () => {});

        form.open();
        form.chooseMode('amount');
        form.chooseType('etf');
        form.fields.value.name = 'ETF exemplo';
        form.setPrice('12,30');
        form.setQuantity('3');
        expect(form.opening.value.amountText).toBe('36,90');
        form.setPrice('abc');
        expect(form.priceError.value).toBe(true);
        expect(form.canSubmit.value).toBe(false);
        form.setPrice('12,30');
        expect(form.canSubmit.value).toBe(true);
        form.setTotal('40');
        form.setQuantity('4');
        expect(form.opening.value.amountText).toBe('40');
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
        expect(list.describeQuantity({ ...holding, type: 'fii', quantityMicro: 10000000, averagePrice: 980 })).toBe('investments.quantityOf');
    });
});

describe('dividend form', () => {
    test('a holding in another currency drops the destination of the previous one', () => {
        const foreign = { ...holding, accountId: '30', currency: 'USD' };
        const form = useDividendForm(ui, () => [holding, foreign], () => {});

        form.open();
        expect(form.fields.value.toAccountId).toBe('10');
        form.set('accountId', '30');
        expect(form.fields.value.toAccountId).toBe('0');
    });
});
