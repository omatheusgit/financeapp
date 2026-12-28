// The phone version of the "not enough money" question.
import { watch, type Ref } from 'vue';
import { f7 } from 'framework7-vue';

import { type MissingMoney, missingEntry } from '@/views/base/finance/save/missingMoney.ts';

export function useMissingMoneyPrompt(ui: { tt: (key: string, params?: Record<string, unknown>) => string, formatCents: (cents: number) => string }, missing: Ref<MissingMoney | null>, opened: Ref<boolean>) {
    const { tt, formatCents } = ui;

    // The form closes so that the next page is not behind it, and opens again, still filled in,
    // when that page is left. Going Home gives it up.
    function go(url: string): void {
        const router = f7.views.main.router;
        const origin = router.currentRoute.path;

        const onRoute = (route: { path: string }) => {
            if (route.path === origin) {
                opened.value = true;
            } else if (route.path !== '/') {
                return;
            }

            router.off('routeChanged', onRoute);
        };

        opened.value = false;
        router.on('routeChanged', onRoute);
        router.navigate(url);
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
                ...(value.sourceId ? [{ text: tt('save.missing.transfer'), onClick: entry('transfer') }] : []),
                { text: tt('Cancel') }
            ]
        }).open();
        missing.value = null;
    });
}
