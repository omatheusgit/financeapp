// The maturity notices on the home, shared by the computer and the phone. A failure only hides them.
import { ref, computed } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import { useI18n } from '@/locales/helpers.ts';
import { DISPLAY_HIDDEN_AMOUNT } from '@/consts/numeral.ts';
import type { InvestmentNotice } from '@/models/finance_investment.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

// the home stays compact: the rest is on the Investments screen
export const INVESTMENT_NOTICE_LIMIT = 2;

export function useInvestmentNotice(ui: SaveUi) {
    const { tt, formatCents, formatDateString, handleError, defaultCurrency } = ui;
    const { formatAmountToLocalizedNumeralsWithCurrency } = useI18n();
    const settingsStore = useSettingsStore();

    const notices = ref<InvestmentNotice[]>([]);
    let latest = 0;

    const items = computed<InvestmentNotice[]>(() => notices.value.slice(0, INVESTMENT_NOTICE_LIMIT));
    const hasMore = computed<boolean>(() => notices.value.length > INVESTMENT_NOTICE_LIMIT);

    function reload(): void {
        const request = ++latest;

        services.getInvestmentNotices().then(response => {
            if (request === latest) {
                notices.value = response.data?.result ?? [];
            }
        }).catch(error => {
            logger.warn('failed to load the maturity notices', error);

            if (request === latest) {
                notices.value = [];
            }
        });
    }

    function dismiss(notice: InvestmentNotice): void {
        services.dismissInvestmentNotice({
            accountId: notice.accountId, maturityDate: notice.maturityDate, step: notice.step
        }).then(() => {
            reload();
        }).catch(error => {
            handleError(error, 'Unable to dismiss the notice');
        });
    }

    function getText(notice: InvestmentNotice): string {
        const values = { name: notice.name, days: notice.days, date: formatDateString(notice.maturityDate) };

        if (notice.days === 0) {
            return tt('investments.notice.today', values);
        }

        return tt(notice.days === 1 ? 'investments.notice.tomorrow' : 'investments.notice.inDays', values);
    }

    // follows the "eye" of the home
    function getAmount(notice: InvestmentNotice): string {
        return settingsStore.appSettings.showAmountInHomePage
            ? formatCents(notice.value, notice.currency)
            : formatAmountToLocalizedNumeralsWithCurrency(DISPLAY_HIDDEN_AMOUNT, defaultCurrency.value);
    }

    return { items, hasMore, reload, dismiss, getText, getAmount };
}
