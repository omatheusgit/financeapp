import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';

import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';

import { parseBigDecimal } from '@/lib/numeral.ts';

// Amounts on the dashboard follow the eye button of the top bar.
export function useHomeAmount() {
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();

    function formatCents(cents: number, currency?: string): string {
        const amount = settingsStore.appSettings.showAmountInHomePage ? parseBigDecimal(cents) : DISPLAY_HIDDEN_AMOUNT;
        return formatAmountToLocalizedNumeralsWithCurrency(amount, currency || userStore.currentUserDefaultCurrency);
    }

    return { formatCents };
}
