<template>
    <div class="bills-card">
        <div class="bills-card__head">
            <span class="ebk-tone-badge" :class="`ebk-tone--${getAccountTone()}`">
                <ItemIcon size="36px" :icon-type="getAccountIconType(account?.iconType)" :icon-id="account?.icon ?? ''" :color="account?.color" />
            </span>
            <div class="bills-card__title">
                <div class="bills-card__name">{{ card.name }}</div>
                <div class="bills-card__due" v-if="card.statement">{{ tt('format.misc.billsDueOn', { date: formatDate(card.statement.dueUnixTime) }) }}</div>
            </div>
            <span class="bills-chip" :class="`bills-chip--${tone}`" v-if="card.statement">{{ statusText }}</span>
        </div>

        <template v-if="card.configured && card.statement">
            <div class="bills-card__amount" :class="{ 'bills-text-expense': card.statement.status !== 'paid' && card.statement.amount > 0 }">
                {{ formatCents(card.statement.status === 'paid' ? card.statement.paidAmount : card.statement.amount, card.currency) }}
            </div>
        </template>
        <div class="bills-card__hint" v-if="declaredNote">{{ declaredNote }}</div>
        <div class="bills-card__hint" v-if="!card.configured || !card.statement">{{ tt('Set the closing and due day to see the statement') }}</div>

        <div class="bills-card__limit" v-if="usage">
            <div class="bills-card__limit-row">
                <span>{{ tt('Available limit') }}</span>
                <strong :class="{ 'bills-text-expense': usage.level === 'over' }">{{ formatCents(usage.available, card.currency) }}</strong>
            </div>
            <div class="bills-bar" role="progressbar" aria-valuemin="0" aria-valuemax="100" :aria-valuenow="Math.round(usage.ratio * 100)" :aria-label="tt('Limit used')">
                <div class="bills-bar__fill" :class="`bills-bar__fill--${usage.level}`" :style="{ width: `${Math.round(usage.ratio * 100)}%` }"></div>
            </div>
            <div class="bills-card__limit-note">{{ tt('format.misc.billsLimitUsedOf', { used: formatCents(usage.used, card.currency), limit: formatCents(usage.limit, card.currency) }) }}</div>
        </div>

        <div class="bills-card__actions">
            <slot name="actions"></slot>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import type { Account } from '@/models/account.ts';
import type { CardResponse } from '@/models/finance_bills.ts';
import { getAccountIconType } from '@/lib/icon.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTime } from '@/lib/datetime.ts';
import { getCardLimitUsage } from '@/lib/bills_calendar.ts';
import { getAccountTone } from '@/lib/tone.ts';

const props = defineProps<{
    card: CardResponse;
    account?: Account;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToShortDate } = useI18n();

const usage = computed(() => props.account ? getCardLimitUsage(props.account.numericCreditCardLimit, props.account.numericBalance) : null);

const tone = computed<'ok' | 'over' | 'warning' | 'neutral'>(() => {
    const statement = props.card.statement;

    if (!statement) {
        return 'neutral';
    } else if (statement.status === 'paid') {
        return 'ok';
    } else if (statement.overdue) {
        return 'over';
    } else if (statement.status === 'closed') {
        return 'warning';
    }

    return 'neutral';
});

const statusText = computed<string>(() => {
    const statement = props.card.statement;

    if (statement?.status === 'paid') {
        return tt('Statement paid');
    } else if (statement?.overdue) {
        return tt('Overdue');
    } else if (statement?.status === 'closed') {
        return tt('Statement closed');
    }

    return tt('Statement open');
});

const declaredNote = computed<string>(() => {
    const statement = props.card.statement;

    if (!statement?.declaredTotal) {
        return '';
    }

    const total = formatCents(statement.declaredTotal, props.card.currency);

    return tt(statement.amount > statement.declaredTotal ? 'format.misc.cardTotalExceeded' : 'format.misc.cardTotalInformed', { total });
});

function formatCents(cents: number, currency: string): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency);
}

function formatDate(unixTime: number): string {
    return formatDateTimeToShortDate(parseDateTimeFromUnixTime(unixTime));
}
</script>

<style>
.bills-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    border-radius: 16px;
    padding: 16px;
    background: color-mix(in srgb, currentColor 5%, transparent);
    min-width: 0;
}

.bills-card__head {
    display: flex;
    align-items: center;
    gap: 12px;
}

.bills-card__title {
    flex: 1;
    min-width: 0;
}

.bills-card__name {
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.bills-card__due,
.bills-card__hint,
.bills-card__limit-note {
    font-size: 13px;
    opacity: 0.75;
}

.bills-card__amount {
    font-size: 24px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
}

.bills-card__limit-row {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    font-size: 13px;
    margin-bottom: 6px;
    font-variant-numeric: tabular-nums;
}

.bills-card__limit-note {
    margin-top: 4px;
    font-variant-numeric: tabular-nums;
}

.bills-card__actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
}

.bills-card__actions:empty {
    display: none;
}

.bills-bar {
    height: 6px;
    border-radius: 3px;
    background: color-mix(in srgb, currentColor 14%, transparent);
    overflow: hidden;
}

.bills-bar__fill {
    height: 100%;
    border-radius: 3px;
    transition: width 250ms ease;
}

.bills-bar__fill--ok {
    background: #12a378;
}

.bills-bar__fill--warning {
    background: #f59e0b;
}

.bills-bar__fill--over {
    background: #e5484d;
}

.dark .bills-bar__fill--ok,
.v-theme--dark .bills-bar__fill--ok {
    background: var(--ebk-dark-income);
}

.dark .bills-bar__fill--warning,
.v-theme--dark .bills-bar__fill--warning {
    background: #fbbf24;
}

.dark .bills-bar__fill--over,
.v-theme--dark .bills-bar__fill--over {
    background: var(--ebk-dark-expense);
}

.bills-chip {
    flex: none;
    font-size: 12px;
    font-weight: 600;
    line-height: 1;
    padding: 5px 10px;
    border-radius: 999px;
    background: color-mix(in srgb, currentColor 10%, transparent);
}

.bills-chip--ok {
    color: #047857;
    background: rgba(18, 163, 120, 0.14);
}

.bills-chip--warning {
    color: #a16207;
    background: rgba(245, 158, 11, 0.18);
}

.bills-chip--over {
    color: #c62a2f;
    background: rgba(229, 72, 77, 0.14);
}

.dark .bills-chip--ok,
.v-theme--dark .bills-chip--ok {
    color: var(--ebk-dark-income);
}

.dark .bills-chip--warning,
.v-theme--dark .bills-chip--warning {
    color: #fbbf24;
}

.dark .bills-chip--over,
.v-theme--dark .bills-chip--over {
    color: var(--ebk-dark-expense);
}

@media (prefers-reduced-motion: reduce) {
    .bills-bar__fill {
        transition: none;
    }
}
</style>
