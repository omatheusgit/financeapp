// The screens call these after the server confirmed something new. They return at once, without
// waiting for anything: true means the screen must not show its own "saved" message.
import FinanceAssistant from '@/components/common/FinanceAssistant.vue';

import { TransactionType } from '@/core/transaction.ts';

import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { getBillPaidAnnouncement, getGoalSavedAnnouncement, getReviewDoneAnnouncement, getSavedAnnouncement, type Announcement } from '@/lib/announce_rules.ts';
import type { AssistantCharacter } from '@/lib/assistant_art.ts';
import { celebrate } from '@/lib/celebration.ts';
import { takeFirstCelebrationOfDay } from '@/lib/celebration_day.ts';

type Translate = (key: string, values?: Record<string, unknown>) => string;

let translate: Translate | null = null;

// Given by a component of the running app (FinanceCompanion), where translation works.
export function setAnnounceTranslator(value: Translate): void {
    translate = value;
}

function show(announcement: Announcement, character: AssistantCharacter, onAddAnother?: () => void): void {
    if (!translate) {
        return;
    }

    const full = !!announcement.full && (announcement.full === 'always' || takeFirstCelebrationOfDay(announcement.full));

    celebrate({
        full: full,
        title: translate(announcement.key, { count: announcement.count }),
        text: announcement.textKey ? translate(announcement.textKey) : undefined,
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

export function announceBillPaid({ wasOverdue }: { kind: 'bill' | 'statement', wasOverdue: boolean }): boolean {
    if (!translate) {
        return false;
    }

    useFinanceInsightsStore().loadDailyInsights().then(daily => show(getBillPaidAnnouncement(wasOverdue, daily), 'box'));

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
