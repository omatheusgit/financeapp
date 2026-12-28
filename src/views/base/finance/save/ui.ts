// What each app gives the shared "Guardar" logic: its own toasts, confirmation and formats.
import type { useI18n } from '@/locales/helpers.ts';

export interface SaveUi {
    readonly tt: ReturnType<typeof useI18n>['tt'];
    // takes a locale key
    readonly showToast: (message: string) => void;
    readonly showConfirm: (message: string, confirmed: () => void) => void;
    readonly handleError: (error: unknown, fallback: string) => void;
    readonly defaultCurrency: { readonly value: string };
    readonly formatCents: (cents: number, currency?: string) => string;
    readonly formatDate: (unixTime?: number) => string;
    // a YYYY-MM-DD calendar date
    readonly formatDateString: (date: string) => string;
    readonly getAccountName: (accountId?: string | null) => string;
}
