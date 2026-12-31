// Hands the investments screen's lines to Broto, the assistant of these screens.
import { type ComputedRef, type Ref, watchEffect } from 'vue';

import type { SaveUi } from '@/views/base/finance/save/ui.ts';
import { useSettingsStore } from '@/stores/setting.ts';
import type { InvestmentResponse } from '@/models/finance_investment.ts';
import { setScreenLines } from '@/lib/companion.ts';
import { type InvestmentSummary, getBrotoLines } from '@/lib/finance/investments.ts';

export function useBrotoLines(ui: SaveUi, loaded: Ref<boolean>, holdings: Ref<InvestmentResponse[]>, summary: ComputedRef<InvestmentSummary>): void {
    const settingsStore = useSettingsStore();

    watchEffect(() => {
        const lines = loaded.value ? getBrotoLines(summary.value, holdings.value.length, settingsStore.appSettings.showAmountInHomePage) : [];

        setScreenLines('/finance/investments', lines.map(line => ui.tt(line.key, {
            count: line.count ?? 0,
            amount: line.amount === undefined ? '' : ui.formatCents(line.amount),
            date: line.unixTime ? ui.formatDate(line.unixTime) : ''
        })));
    });
}
