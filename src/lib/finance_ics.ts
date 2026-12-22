import type { CardResponse, RecurringBillResponse } from '@/models/finance_bills.ts';

// Builds an iCalendar file (RFC 5545) with the monthly due dates of fixed bills and card
// statements, so the phone's own calendar can remind them. Names only, no amounts, since
// calendars are often synced elsewhere. UIDs are stable: importing again updates the events.

export interface DueDateTexts {
    readonly bill: (name: string) => string;
    readonly statement: (name: string) => string;
}

const pad = (value: number, size = 2): string => String(value).padStart(size, '0');
const daysInMonth = (year: number, month: number): number => new Date(Date.UTC(year, month, 0)).getUTCDate();
const escapeText = (text: string): string => text.replace(/\\/g, '\\\\').replace(/\n/g, '\\n').replace(/([,;])/g, '\\$1');

// Lines longer than 75 bytes are folded, never inside a character.
function fold(line: string): string {
    const encoder = new TextEncoder();
    let result = '';
    let size = 0;

    for (const char of line) {
        const bytes = encoder.encode(char).length;

        if (size + bytes > 75) {
            result += '\r\n ';
            size = 1;
        }

        result += char;
        size += bytes;
    }

    return result;
}

// Day 29 to 31 fall on the last day of shorter months, like in the app.
function monthlyRule(dueDay: number): string {
    if (dueDay <= 28) {
        return `FREQ=MONTHLY;BYMONTHDAY=${dueDay}`;
    }

    const days = Array.from({ length: dueDay - 27 }, (_, i) => 28 + i).join(',');
    return `FREQ=MONTHLY;BYMONTHDAY=${days};BYSETPOS=-1`;
}

function event(uid: string, title: string, year: number, month: number, dueDay: number, until: string, stamp: string): string[] {
    const day = Math.min(dueDay, daysInMonth(year, month));

    return [
        'BEGIN:VEVENT',
        `UID:${uid}@financeapp`,
        `DTSTAMP:${stamp}`,
        `DTSTART;VALUE=DATE:${year}${pad(month)}${pad(day)}`,
        `RRULE:${monthlyRule(dueDay)}${until ? `;UNTIL=${until}` : ''}`,
        `SUMMARY:${escapeText(title)}`,
        'TRANSP:TRANSPARENT',
        'BEGIN:VALARM',
        'ACTION:DISPLAY',
        `DESCRIPTION:${escapeText(title)}`,
        'TRIGGER:-PT15H', // 9h on the day before
        'END:VALARM',
        'END:VEVENT'
    ];
}

// Returns null when there is nothing to put in the calendar.
export function buildDueDatesCalendar(bills: readonly RecurringBillResponse[], cards: readonly CardResponse[], texts: DueDateTexts, now: Date): string | null {
    const year = now.getFullYear();
    const month = now.getMonth() + 1;
    const currentKey = year * 12 + month;
    const stamp = now.toISOString().replace(/[-:]/g, '').replace(/\.\d+/, '');
    const events: string[] = [];

    for (const bill of bills) {
        const endKey = bill.endYear ? bill.endYear * 12 + bill.endMonth : 0;
        const startKey = bill.startYear * 12 + bill.startMonth;

        if (!bill.active || (endKey && endKey < Math.max(currentKey, startKey))) {
            continue;
        }

        const future = startKey > currentKey;
        const until = endKey ? `${bill.endYear}${pad(bill.endMonth)}${pad(daysInMonth(bill.endYear, bill.endMonth))}` : '';

        events.push(...event(`bill-${bill.id}`, texts.bill(bill.name), future ? bill.startYear : year, future ? bill.startMonth : month, bill.dueDay, until, stamp));
    }

    for (const card of cards) {
        if (card.configured && card.dueDay > 0) {
            events.push(...event(`card-${card.accountId}`, texts.statement(card.name), year, month, card.dueDay, '', stamp));
        }
    }

    if (!events.length) {
        return null;
    }

    const lines = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//financeapp//due dates//PT', 'CALSCALE:GREGORIAN', ...events, 'END:VCALENDAR'];

    return lines.map(fold).join('\r\n') + '\r\n';
}
