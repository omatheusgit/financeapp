import { describe, expect, it } from 'vitest';

import { canSaveBillForm, emptyBillForm, pickBillPaymentAccount, toBillSaveRequest } from '@/lib/bill_form.ts';

describe('bill form', () => {
    it('needs a name and a valid month range', () => {
        const form = emptyBillForm(2027, 1);
        expect(canSaveBillForm(form)).toBe(false);
        form.name = 'Aluguel';
        expect(canSaveBillForm(form)).toBe(true);
        form.endMonth = '2026-12';
        expect(canSaveBillForm(form)).toBe(false);
    });

    it('sends no account or category as zero', () => {
        const req = toBillSaveRequest({ ...emptyBillForm(2027, 3), name: ' Internet ' });
        expect(req).toMatchObject({ name: 'Internet', accountId: '0', categoryId: '0', startYear: 2027, startMonth: 3, endYear: 0 });
    });

    it('pays from the account of the bill before the last used one', () => {
        expect(pickBillPaymentAccount(['1', '2', '3'], '2', '3')).toBe('2');
        expect(pickBillPaymentAccount(['1', '2', '3'], '0', '3')).toBe('3');
        expect(pickBillPaymentAccount(['1', '2'], '9', null)).toBe('1');
        expect(pickBillPaymentAccount([], '9', null)).toBe('');
    });
});
