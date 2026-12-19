// Pure helpers for the card statement payment dialog. The rules (which source account is
// accepted, how the transfer is created) live in pkg/finance/cards; these only shape the form.

export const CARD_PAYMENT_LAST_SOURCE_KEY = 'financeapp_card_payment_last_source_account';

// Account category ids of the base (src/core/account.ts): checking and savings accounts.
const PAYMENT_SOURCE_CATEGORIES = [2, 8];

export interface CardPaymentSourceCandidate {
    readonly id: string;
    readonly name: string;
    readonly category: number;
    readonly currency: string;
    readonly hidden: boolean;
}

// Visible checking and savings accounts in the card's currency, in the given order.
export function getCardPaymentSourceAccounts<T extends CardPaymentSourceCandidate>(accounts: T[], currency: string): T[] {
    return accounts.filter(account => !account.hidden && account.currency === currency && PAYMENT_SOURCE_CATEGORIES.includes(account.category));
}

// The last used account when it is still a valid choice, otherwise the first one ('' if none).
export function pickCardPaymentSourceAccount(sources: CardPaymentSourceCandidate[], lastUsedId: string | null): string {
    if (lastUsedId && sources.some(source => source.id === lastUsedId)) {
        return lastUsedId;
    }

    return sources[0]?.id ?? '';
}

// A yyyy-mm-dd value of a date input, as the local date.
export function toDateInputValue(date: Date): string {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;
}

// Unix time of the payment date: now when the date is today, otherwise noon of that local day.
// Returns 0 for an invalid value.
export function getCardPaymentUnixTime(value: string, now: Date = new Date()): number {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);

    if (!match) {
        return 0;
    }

    if (value === toDateInputValue(now)) {
        return Math.floor(now.getTime() / 1000);
    }

    const date = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]), 12, 0, 0);

    if (date.getMonth() !== Number(match[2]) - 1) {
        return 0;
    }

    return Math.floor(date.getTime() / 1000);
}
