// The phone version of the "not enough money" question.
import { watch, type Ref } from 'vue';
import { f7 } from 'framework7-vue';

import { type MissingMoney, missingEntry } from '@/views/base/finance/save/missingMoney.ts';

export function useMissingMoneyPrompt(ui: { tt: (key: string, params?: Record<string, unknown>) => string, formatCents: (cents: number) => string }, missing: Ref<MissingMoney | null>, leave: () => void) {
    const { tt, formatCents } = ui;

    function go(url: string): void {
        // the form closes so that the page opened next is not behind it
        leave();
        f7.views.main.router.navigate(url);
    }

    watch(missing, value => {
        if (!value) {
            return;
        }

        const entry = (kind: 'income' | 'transfer') => () => {
            const query = Object.entries(missingEntry(value, kind)).map(([key, item]) => `${key}=${item}`).join('&');
            go(`/transaction/add?${query}&noTransactionDraft=true`);
        };

        f7.dialog.create({
            title: tt('save.missing.title'),
            text: tt('save.missing.text', { name: value.accountName, amount: formatCents(value.amount) }),
            verticalButtons: true,
            buttons: [
                { text: tt('save.missing.setBalance'), onClick: () => go('/finance/current-balance') },
                { text: tt('save.missing.income'), onClick: entry('income') },
                { text: tt('save.missing.transfer'), onClick: entry('transfer') },
                { text: tt('Cancel') }
            ]
        }).open();
        missing.value = null;
    });
}
