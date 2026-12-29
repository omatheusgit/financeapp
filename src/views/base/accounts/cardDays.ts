import { computed, ref } from 'vue';

import { useAccountsStore } from '@/stores/account.ts';

import type { Account } from '@/models/account.ts';
import { KnownErrorCode } from '@/consts/api.ts';
import services from '@/lib/services.ts';
import { type CardDays, type CardDaysNotice, getCardDaysNotice, getInitialCardDays, getStatementDate, shouldSaveCardDays } from '@/lib/finance_card_days.ts';

// Closing and due day in the account form, saved as the card settings after the account.
export function useCardDaysForm() {
    const accountsStore = useAccountsStore();

    const cardDays = ref<CardDays>({ closingDay: 0, dueDay: 0 });
    // false while the saved days are unknown: nothing is shown as typed and nothing is overwritten
    const cardDaysLoaded = ref<boolean>(false);
    let initial: CardDays = { closingDay: 0, dueDay: 0 };
    let configured = false;
    let session = 0;

    // the saved days are only read after cardDays changes, so this stays up to date
    const cardDaysNotice = computed<CardDaysNotice>(() => cardDaysLoaded.value
        ? getCardDaysNotice(cardDays.value, initial, configured)
        : { key: 'cardDaysFormHint', level: 'info' });

    function resetCardDays(): void {
        session++;
        initial = { closingDay: 0, dueDay: 0 };
        configured = false;
        cardDays.value = { ...initial };
        cardDaysLoaded.value = true;
    }

    function loadCardDays(accountId: string, statementDate: number | undefined): void {
        resetCardDays();
        cardDaysLoaded.value = false;

        const current = session;
        const now = new Date();

        services.getFinanceCards({ year: now.getFullYear(), month: now.getMonth() + 1 }).then(response => {
            if (current !== session) {
                return;
            }

            const card = response.data?.result?.find(item => item.accountId === accountId);
            initial = getInitialCardDays(card, statementDate);
            configured = !!card?.configured;
            cardDays.value = { ...initial };
            cardDaysLoaded.value = true;
        }).catch(() => {
            // the rest of the form still works; the days can be set in Bills
        });
    }

    // Saves the account (with the statement date following the closing day) and then the card days.
    async function saveAccountWithCardDays(account: Account, hasDays: boolean, isEdit: boolean, saveAccount: () => Promise<Account>): Promise<Account> {
        const apply = hasDays && cardDaysLoaded.value;
        const days = { ...cardDays.value };
        const saveDays = apply && account.visible && shouldSaveCardDays(days, initial, configured);

        if (apply) {
            account.creditCardStatementDate = getStatementDate(days, account.creditCardStatementDate);
        }

        let saved: Account;

        try {
            saved = await saveAccount();
        } catch (error) {
            // only the days changed (e.g. the due day): there is nothing to change in the account
            const errorCode = (error as { error?: { errorCode?: number } }).error?.errorCode;

            if (!saveDays || !isEdit || errorCode !== KnownErrorCode.NothingWillBeUpdated) {
                throw error;
            }

            saved = account;
        }

        if (saveDays) {
            await services.saveFinanceCardSettings({ accountId: saved.id, closingDay: days.closingDay, dueDay: days.dueDay });
            initial = days;
            configured = true;
            accountsStore.updateAccountListInvalidState(true);
        }

        return saved;
    }

    return { cardDays, cardDaysLoaded, cardDaysNotice, resetCardDays, loadCardDays, saveAccountWithCardDays };
}
