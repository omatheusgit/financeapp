import services from '@/lib/services.ts';
import { buildDueDatesCalendar, type DueDateTexts } from '@/lib/finance_ics.ts';
import type { CardResponse } from '@/models/finance_bills.ts';

// Returns false when there is nothing to add to the calendar.
export async function downloadDueDatesCalendar(cards: readonly CardResponse[], texts: DueDateTexts): Promise<boolean> {
    const response = await services.getAllRecurringBills();
    const calendar = buildDueDatesCalendar(response.data?.result ?? [], cards, texts, new Date());

    if (!calendar) {
        return false;
    }

    const link = document.createElement('a');
    link.href = URL.createObjectURL(new Blob([calendar], { type: 'text/calendar;charset=utf-8' }));
    link.download = 'vencimentos.ics';
    link.className = 'external'; // Framework7 treats other links as app pages
    document.body.appendChild(link);
    link.click();
    link.remove();
    return true;
}
