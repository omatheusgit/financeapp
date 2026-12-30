import { beforeEach, describe, expect, test, vi } from 'vitest';

// Fictitious data only.
const getLoanSummary = vi.fn<() => Promise<unknown>>();
const appSettings = { showAmountInHomePage: true };

vi.mock('@/lib/services.ts', () => ({ default: { getLoanSummary } }));
vi.mock('@/lib/logger.ts', () => ({ default: { warn: () => {} } }));
vi.mock('@/locales/helpers.ts', () => ({ useI18n: () => ({ formatAmountToLocalizedNumeralsWithCurrency: (amount: string) => `R$ ${amount}` }) }));
vi.mock('@/stores/account.ts', () => ({ useAccountsStore: () => ({ loadAllAccounts: () => Promise.resolve() }) }));
vi.mock('@/stores/setting.ts', () => ({ useSettingsStore: () => ({ appSettings }) }));
vi.mock('@/stores/transaction.ts', () => ({ useTransactionsStore: () => ({}) }));
vi.mock('@/stores/overview.ts', () => ({ useOverviewStore: () => ({}) }));

const { useLoanReminder } = await import('@/views/base/finance/loans/loanReminder.ts');

const ui = {
    tt: (key: string) => key,
    formatCents: (cents: number) => `R$ ${cents}`,
    formatDueDate: (date: string) => date,
    defaultCurrency: { value: 'BRL' }
} as unknown as Parameters<typeof useLoanReminder>[0];

function summary(people: string[]) {
    return {
        data: {
            result: {
                loans: people.map((person, index) => ({ id: String(index), person })),
                reminders: people.map((person, index) => ({ loanId: String(index), person, number: 1, dueDate: '2026-12-01', amount: 100, state: 'late' }))
            }
        }
    };
}

async function loaded() {
    const reminder = useLoanReminder(ui);
    reminder.reload();
    await new Promise(resolve => setTimeout(resolve));
    return reminder;
}

describe('home reminder', () => {
    beforeEach(() => {
        getLoanSummary.mockReset();
        appSettings.showAmountInHomePage = true;
    });

    test('shows two loans at most and offers the rest', async () => {
        getLoanSummary.mockResolvedValue(summary(['Pessoa A', 'Pessoa B', 'Pessoa C']));
        const { items, hasMore } = await loaded();

        expect(items.value.map(item => item.person)).toEqual(['Pessoa A', 'Pessoa B']);
        expect(hasMore.value).toBe(true);
    });

    test('words a late one, one due today and one without a name', async () => {
        getLoanSummary.mockResolvedValue(summary(['Pessoa A']));
        const { items, getText } = await loaded();
        const item = items.value[0]!;

        expect(getText(item)).toBe('format.misc.loanReminderLate');
        expect(getText({ ...item, state: 'due_today' })).toBe('format.misc.loanReminderToday');
        expect(getText({ ...item, person: '' })).toBe('format.misc.loanReminderLateNoName');
        expect(getText({ ...item, person: '', state: 'due_today' })).toBe('loan.reminderTodayNoName');
    });

    test('hides the amount when the home hides values', async () => {
        getLoanSummary.mockResolvedValue(summary(['Pessoa A']));
        const { items, getAmount } = await loaded();

        expect(getAmount(items.value[0]!)).toBe('R$ 100');
        appSettings.showAmountInHomePage = false;
        expect(getAmount(items.value[0]!)).not.toContain('100');
    });

    test('a failure hides the card, also one that was showing', async () => {
        getLoanSummary.mockResolvedValue(summary(['Pessoa A']));
        const reminder = await loaded();
        getLoanSummary.mockRejectedValue(new Error('offline'));
        reminder.reload();
        await new Promise(resolve => setTimeout(resolve));

        expect(reminder.items.value).toEqual([]);
        expect(reminder.hasMore.value).toBe(false);
    });
});
