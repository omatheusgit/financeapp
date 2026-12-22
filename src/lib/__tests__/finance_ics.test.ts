import { describe, expect, test } from 'vitest';

import { buildDueDatesCalendar } from '@/lib/finance_ics.ts';
import type { CardResponse, RecurringBillResponse } from '@/models/finance_bills.ts';

const texts = { bill: (name: string) => `Pagar: ${name}`, statement: (name: string) => `Fatura: ${name}` };
const now = new Date(2027, 1, 10, 12); // February 2027

const bill = (values: Partial<RecurringBillResponse>): RecurringBillResponse => ({
    id: '1', name: 'Aluguel', accountId: '0', categoryId: '0', expectedAmount: 150000, dueDay: 5,
    startYear: 2026, startMonth: 1, endYear: 0, endMonth: 0, active: true, displayOrder: 1, ...values
});

describe('buildDueDatesCalendar', () => {
    test('one monthly event per active bill and configured card', () => {
        const ics = buildDueDatesCalendar(
            [bill({}), bill({ id: '2', active: false }), bill({ id: '3', endYear: 2027, endMonth: 1 })],
            [{ accountId: '9', name: 'Cartão', currency: 'BRL', configured: true, closingDay: 1, dueDay: 8 } as CardResponse],
            texts, now) ?? '';

        expect(ics.match(/BEGIN:VEVENT/g)).toHaveLength(2);
        expect(ics).toContain('UID:bill-1@financeapp');
        expect(ics).toContain('DTSTART;VALUE=DATE:20270205');
        expect(ics).toContain('RRULE:FREQ=MONTHLY;BYMONTHDAY=5\r\n');
        expect(ics).toContain('SUMMARY:Fatura: Cartão');
        expect(ics).not.toContain('1500');
    });

    test('a day after the 28th falls on the last day of shorter months and respects the end', () => {
        const ics = buildDueDatesCalendar([bill({ dueDay: 31, endYear: 2027, endMonth: 6, name: 'Luz; água, gás' })], [], texts, now) ?? '';

        expect(ics).toContain('DTSTART;VALUE=DATE:20270228');
        expect(ics).toContain('RRULE:FREQ=MONTHLY;BYMONTHDAY=28,29,30,31;BYSETPOS=-1;UNTIL=20270630');
        expect(ics).toContain('SUMMARY:Pagar: Luz\\; água\\, gás');
    });

    test('starts at the first month of a future bill and folds long lines', () => {
        const ics = buildDueDatesCalendar([bill({ startYear: 2027, startMonth: 4, name: 'á'.repeat(80) })], [], texts, now) ?? '';

        expect(ics).toContain('DTSTART;VALUE=DATE:20270405');
        expect(ics.split('\r\n').every(line => new TextEncoder().encode(line).length <= 75)).toBe(true);
    });

    test('is empty when there is nothing to remind', () => {
        expect(buildDueDatesCalendar([], [], texts, now)).toBeNull();
    });
});
