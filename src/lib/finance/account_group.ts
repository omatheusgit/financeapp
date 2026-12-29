// The group each account of "Saldo das contas" belongs to, matching what "Quanto sobra" counts.

import { AccountCategory } from '@/core/account.ts';
import type { Account } from '@/models/account.ts';

export function getAccountGroup(account: Pick<Account, 'id' | 'category'>, companyIds: readonly string[], boxIds: readonly string[]): string {
    if (companyIds.includes(account.id)) {
        return 'Company';
    }

    switch (account.category) {
        case AccountCategory.CreditCard.type:
            return 'Card';
        case AccountCategory.DebtAccount.type:
            return 'Debt';
        case AccountCategory.Receivables.type:
            return 'To receive';
    }

    if (account.category === AccountCategory.MealVoucher.type) {
        return 'Voucher';
    }

    if (boxIds.includes(account.id)) {
        return 'Put aside';
    }

    const spendable = account.category === AccountCategory.Cash.type
        || account.category === AccountCategory.CheckingAccount.type
        || account.category === AccountCategory.VirtualAccount.type;

    return spendable ? 'For spending' : 'Put aside';
}
