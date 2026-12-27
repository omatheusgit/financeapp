<template>
    <div class="ebk-review" :aria-label="tt('Review queue')">
        <div class="ebk-review__stage">
            <div class="ebk-review__ghost ebk-review__ghost--2" aria-hidden="true" v-if="upcomingCount > 1"></div>
            <div class="ebk-review__ghost ebk-review__ghost--1" aria-hidden="true" v-if="upcomingCount > 0"></div>

            <div class="ebk-review__card" tabindex="0" role="group" :aria-label="`${description}, ${amount}`"
                 :class="{ 'ebk-review__card--dragging': dragging }" :style="cardStyle"
                 v-bind="handlers" @keydown.right.prevent="emit('confirm')" @keydown.left.prevent="emit('edit')">
                <span class="ebk-review__hint ebk-review__hint--confirm" :class="{ 'ebk-review__hint--on': pendingDecision === 'confirm' }"
                      :style="{ opacity: hintOpacity('confirm') }" aria-hidden="true">{{ tt('Confirm') }}</span>
                <span class="ebk-review__hint ebk-review__hint--edit" :class="{ 'ebk-review__hint--on': pendingDecision === 'edit' }"
                      :style="{ opacity: hintOpacity('edit') }" aria-hidden="true">{{ tt('Edit') }}</span>

                <div class="ebk-review__amount" :style="{ color: amountColor }">{{ amount }}</div>
                <div class="ebk-review__description">{{ description }}</div>

                <div class="ebk-review__chips">
                    <span class="ebk-review__chip" v-if="category">
                        <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getTransactionTone(category.type, item.type)}`">
                            <ItemIcon size="1.125rem" :icon-type="getCategoryIconType(category.iconType)"
                                      :icon-id="category.icon" :color="category.color" />
                        </span>
                        <span>{{ category.name }}</span>
                    </span>
                    <span class="ebk-review__chip" v-if="account">
                        <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getAccountTone()}`">
                            <ItemIcon size="1.125rem" :icon-type="getAccountIconType(account.iconType)"
                                      :icon-id="account.icon" :color="account.color" />
                        </span>
                        <span>{{ account.name }}</span>
                    </span>
                </div>

                <div class="ebk-review__date">{{ date }}</div>
            </div>
        </div>

        <div class="ebk-review__actions">
            <button type="button" class="ebk-review__button ebk-review__button--edit" @click="emit('edit')">{{ tt('Edit') }}</button>
            <button type="button" class="ebk-review__button ebk-review__button--confirm" @click="emit('confirm')">{{ tt('Confirm') }}</button>
        </div>
        <div class="ebk-review__secondary">
            <button type="button" class="ebk-review__undo" :disabled="!canUndo" @click="emit('undo')">{{ tt('Undo') }}</button>
            <span class="ebk-review__progress" role="status">{{ progressText }}</span>
        </div>
        <p class="ebk-review__tip">{{ tt('Swipe right to confirm, left to edit.') }}</p>
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import type { TransactionInfoResponse } from '@/models/transaction.ts';

import { getAccountIconType, getCategoryIconType } from '@/lib/icon.ts';
import { getSwipeThreshold } from '@/lib/review_queue.ts';
import { useSwipeCard } from '@/lib/swipe_card.ts';
import { getAccountTone, getTransactionTone } from '@/lib/tone.ts';

interface ReviewChipSource {
    readonly name: string;
    readonly icon: string;
    readonly iconType: number;
    readonly color: string;
    readonly type?: number;
}

defineProps<{
    item: TransactionInfoResponse;
    category?: ReviewChipSource;
    account?: ReviewChipSource;
    /** Entries waiting behind this one, only used to draw the stack. */
    upcomingCount: number;
    amount: string;
    amountColor?: string;
    description: string;
    date: string;
    progressText: string;
    canUndo: boolean;
}>();

const emit = defineEmits<{
    (e: 'confirm'): void;
    (e: 'edit'): void;
    (e: 'undo'): void;
}>();

const { tt } = useI18n();


const { deltaX, dragging, pendingDecision, handlers } = useSwipeCard(decision => decision === 'confirm' ? emit('confirm') : emit('edit'));

const cardStyle = computed(() => ({
    transform: `translateX(${deltaX.value}px) rotate(${deltaX.value / 24}deg)`
}));

function hintOpacity(side: 'confirm' | 'edit'): number {
    const progress = Math.min(1, Math.abs(deltaX.value) / getSwipeThreshold(320));
    return (side === 'confirm' ? deltaX.value > 0 : deltaX.value < 0) ? progress : 0;
}
</script>

<style>
.ebk-review {
    --rv-card: #fff;
    --rv-card-edge: rgba(22, 34, 42, 0.08);
    --rv-ghost: #efedf8;
    --rv-text: #1b1a2e;
    --rv-muted: #5f5a73;
    --rv-chip: rgba(47, 76, 192, 0.1);
    --rv-primary: #2f4cc0;
    --rv-on-primary: #fff;
    --rv-confirm: #12a378;
    --rv-edit: #a16207;
    --rv-shadow: 0 8px 24px rgba(22, 34, 42, 0.1);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
    width: 100%;
    max-width: 440px;
    margin-inline: auto;
    color: var(--rv-text);
}

.v-theme--dark .ebk-review,
:root.dark .ebk-review {
    --rv-card: var(--ebk-dark-card-inner);
    --rv-card-edge: rgba(238, 235, 247, 0.08);
    --rv-ghost: var(--ebk-dark-card);
    --rv-text: var(--ebk-dark-text);
    --rv-muted: #b4afc9;
    --rv-chip: rgba(var(--ebk-dark-brand-rgb), 0.16);
    --rv-primary: var(--ebk-dark-brand);
    --rv-on-primary: var(--ebk-dark-background);
    --rv-confirm: var(--ebk-dark-income);
    --rv-edit: #fbbf24;
    --rv-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
}

.ebk-review__stage {
    position: relative;
    width: 100%;
    padding-bottom: 20px;
}

.ebk-review__ghost {
    position: absolute;
    inset: 0 0 20px;
    border-radius: 16px;
    background: var(--rv-ghost);
    box-shadow: var(--rv-shadow);
}

.ebk-review__ghost--1 {
    transform: translateY(10px) scale(0.95);
}

.ebk-review__ghost--2 {
    transform: translateY(20px) scale(0.9);
    opacity: 0.7;
}

.ebk-review__card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-height: 260px;
    padding: 28px 24px 20px;
    border-radius: 16px;
    background: var(--rv-card);
    box-shadow: var(--rv-shadow), inset 0 0 0 1px var(--rv-card-edge);
    touch-action: pan-y;
    user-select: none;
    cursor: grab;
    transition: transform 220ms var(--ebk-spring, cubic-bezier(0.34, 1.56, 0.64, 1));
    animation: ebk-rise 260ms var(--ebk-spring, cubic-bezier(0.34, 1.56, 0.64, 1)) both;
}

.ebk-review__card:focus-visible {
    outline: 2px solid var(--rv-primary);
    outline-offset: 3px;
}

.ebk-review__card--dragging {
    transition: none;
    cursor: grabbing;
}

.ebk-review__hint {
    position: absolute;
    top: 14px;
    padding: 2px 10px;
    border: 2px solid currentColor;
    border-radius: 8px;
    font-size: 0.8125rem;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    opacity: 0;
    pointer-events: none;
}

.ebk-review__hint--confirm {
    left: 16px;
    color: var(--rv-confirm);
    transform: rotate(-8deg);
}

.ebk-review__hint--edit {
    right: 16px;
    color: var(--rv-edit);
    transform: rotate(8deg);
}

.ebk-review__amount {
    margin-top: 12px;
    font-size: 2.25rem;
    font-weight: 800;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
}

.ebk-review__description {
    font-size: 1.125rem;
    font-weight: 600;
    overflow-wrap: anywhere;
}

.ebk-review__chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.ebk-review__chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    max-width: 100%;
    padding: 4px 12px 4px 8px;
    border-radius: 999px;
    background: var(--rv-chip);
    font-size: 0.875rem;
}

.ebk-review__chip > span:last-child {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.ebk-review__date {
    margin-top: auto;
    color: var(--rv-muted);
    font-size: 0.875rem;
}

.ebk-review__actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
    width: 100%;
}

.ebk-review__button {
    min-height: 48px;
    border: 2px solid var(--rv-primary);
    border-radius: 12px;
    background: transparent;
    color: var(--rv-primary);
    font: inherit;
    font-weight: 700;
    cursor: pointer;
    transition: transform 150ms var(--ebk-spring, ease), background-color 150ms ease;
}

.ebk-review__button:active {
    transform: scale(0.97);
}

.ebk-review__button--confirm {
    background: var(--rv-primary);
    color: var(--rv-on-primary);
}

.ebk-review__button:focus-visible,
.ebk-review__undo:focus-visible {
    outline: 2px solid var(--rv-primary);
    outline-offset: 2px;
}

.ebk-review__secondary {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    color: var(--rv-muted);
    font-size: 0.875rem;
}

.ebk-review__secondary > * {
    flex: none;
    width: auto;
    white-space: nowrap;
}

.ebk-review__undo {
    min-height: 40px;
    margin: 0;
    padding: 0 12px 0 0;
    text-align: left;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--rv-primary);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
}

.ebk-review__undo:disabled {
    color: var(--rv-muted);
    opacity: 0.5;
    cursor: default;
}

.ebk-review__tip {
    margin: 0;
    color: var(--rv-muted);
    font-size: 0.8125rem;
    text-align: center;
}

@media (prefers-reduced-motion: reduce) {
    .ebk-review__card,
    .ebk-review__button {
        transition: none;
        animation: none;
    }
}
</style>
