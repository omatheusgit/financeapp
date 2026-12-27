// The screens call these after the server confirmed something new. They return at once, without
// waiting for anything: true means the screen must not show its own "saved" message.
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { TransactionType } from '@/core/transaction.ts';

import { useFinanceAchievementsStore } from '@/stores/financeAchievements.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { getBillPaidAnnouncement, getGoalSavedAnnouncement, getReviewDoneAnnouncement, getSavedAnnouncement, type Announcement } from '@/lib/announce_rules.ts';
import type { AssistantCharacter } from '@/lib/assistant_art.ts';
import { celebrate } from '@/lib/celebration.ts';
import { takeFirstCelebrationOfDay } from '@/lib/celebration_day.ts';

type Translate = (key: string, values?: Record<string, unknown>) => string;

let translate: Translate | null = null;
// null while the values are hidden
let formatMoney: (cents: number) => string | null = () => null;

// Given by a component of the running app (FinanceCompanion), where translation works.
export function setAnnounceTranslator(value: Translate, money: (cents: number) => string | null): void {
    translate = value;
    formatMoney = money;
}

function getText(announcement: Announcement): string | undefined {
    if (!translate) {
        return undefined;
    }

    const purchase = announcement.purchase;

    if (!purchase) {
        return announcement.textKey ? translate(announcement.textKey) : undefined;
    }

    const amount = purchase.amount === null ? null : formatMoney(purchase.amount);

    if (purchase.name) {
        return translate(amount ? 'celebration.purchaseText' : 'celebration.purchaseTextNoAmount', { name: purchase.name, amount: amount });
    }

    return amount ? translate('celebration.purchasesText', { amount: amount }) : undefined;
}

function show(announcement: Announcement, character: AssistantCharacter, onAddAnother?: () => void): void {
    if (!translate) {
        return;
    }

    const full = !!announcement.full && (announcement.full === 'always' || takeFirstCelebrationOfDay(announcement.full));

    celebrate({
        full: full,
        title: translate(announcement.key, { count: announcement.count }),
        text: getText(announcement),
        hint: translate('celebration.tapToClose'),
        confetti: announcement.party,
        actionText: onAddAnother ? translate('Add another') : undefined,
        onAction: onAddAnother,
        illustration: FinanceAssistant,
        illustrationProps: { character: character, mood: announcement.party ? 'celebrating' : 'normal' }
    });
}

export function announceTransactionSaved({ transaction, queued, goalId, onAddAnother }: {
    transaction: { readonly type: number, readonly time: number };
    queued?: boolean;
    goalId?: string;
    onAddAnother?: () => void;
}): boolean {
    const isIncome = transaction.type === TransactionType.Income;

    // a transfer that is not saving for a goal keeps the message of the screen
    if (!translate || (!goalId && !isIncome && transaction.type !== TransactionType.Expense)) {
        return false;
    }

    const character: AssistantCharacter = goalId ? 'piggy' : 'coin';

    if (queued) {
        show({ key: 'celebration.offline', party: false }, character, onAddAnother);
        return true;
    }

    const future = transaction.time > Date.now() / 1000 + 86400;
    const store = useFinanceInsightsStore();

    store.loadDailyInsights().then(daily => {
        show(getSavedAnnouncement(goalId ? 'goal' : (isIncome ? 'income' : 'expense'), future, daily), character, onAddAnother);
    });

    return true;
}

// "statementPaidUnixTime" is the payment time of the statement just marked paid.
export function announceBillPaid({ wasOverdue, statementPaidUnixTime }: { kind: 'bill' | 'statement', wasOverdue: boolean, statementPaidUnixTime?: number }): boolean {
    if (!translate) {
        return false;
    }

    const finished = statementPaidUnixTime ? useFinanceAchievementsStore().claimFinishedPurchases(statementPaidUnixTime) : Promise.resolve([]);

    Promise.all([useFinanceInsightsStore().loadDailyInsights(), finished]).then(([daily, purchases]) => {
        show(getBillPaidAnnouncement(wasOverdue, daily, purchases), purchases.length ? 'piggy' : 'box');
    });

    return true;
}

export function announceReviewDone(): boolean {
    if (!translate) {
        return false;
    }

    useFinanceInsightsStore().loadDailyInsights().then(daily => show(getReviewDoneAnnouncement(daily), 'note'));

    return true;
}

export function announceGoalSaved({ completed }: { completed: boolean }): boolean {
    if (!translate) {
        return false;
    }

    useFinanceInsightsStore().loadDailyInsights().then(daily => show(getGoalSavedAnnouncement(completed, daily), 'piggy'));

    return true;
}
