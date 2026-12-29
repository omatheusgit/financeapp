// The closing and due day typed in the credit card form. The card settings (statements and
// reminders) are the source; the account statement date only follows the closing day.
import { canSaveCardForm } from '@/lib/bill_form.ts';
import type { CardResponse } from '@/models/finance_bills.ts';

// The account statement date cannot go past this day.
const MAX_STATEMENT_DATE = 28;

export interface CardDays {
    closingDay: number; // 0 is an empty field
    dueDay: number;
}

/** A card without days keeps the statement date typed before as its closing day. */
export function getInitialCardDays(card: CardResponse | undefined, statementDate: number | undefined): CardDays {
    if (card?.configured) {
        return { closingDay: card.closingDay, dueDay: card.dueDay };
    }

    return { closingDay: statementDate ?? 0, dueDay: 0 };
}

export function areCardDaysComplete(days: CardDays): boolean {
    return canSaveCardForm({ accountId: '', name: '', configured: false, ...days });
}

export function getCardDaysProblem(days: CardDays): string {
    const outOfRange = [days.closingDay, days.dueDay].some(day => day !== 0 && !(Number.isInteger(day) && day >= 1 && day <= 31));

    if (outOfRange) {
        return 'Closing and due days go from 1 to 31';
    }

    return days.closingDay > 0 && days.closingDay === days.dueDay ? 'Closing day and due day must be different' : '';
}

export function getStatementDate(days: CardDays, current: number | undefined): number | undefined {
    if (!Number.isInteger(days.closingDay) || days.closingDay < 1 || days.closingDay > 31) {
        return current;
    }

    return days.closingDay <= MAX_STATEMENT_DATE ? days.closingDay : 0;
}

export function shouldSaveCardDays(days: CardDays, initial: CardDays, configured: boolean): boolean {
    return areCardDaysComplete(days) && (!configured || days.closingDay !== initial.closingDay || days.dueDay !== initial.dueDay);
}
