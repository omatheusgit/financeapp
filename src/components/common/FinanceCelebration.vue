<template>
    <div class="finance-celebration" role="status" @click="emit('close', false)"
         :class="[full ? 'finance-celebration--full' : 'finance-celebration--short', { 'finance-celebration--dark': dark, 'finance-celebration--still': still }]">
        <span class="finance-celebration__confetti" aria-hidden="true" v-if="confetti">
            <span class="finance-celebration__piece" :key="index" :style="piece" v-for="(piece, index) in pieces"></span>
        </span>
        <component class="finance-celebration__illustration" :is="illustration" v-bind="illustrationProps" v-if="illustration" />
        <div class="finance-celebration__texts">
            <div class="finance-celebration__title">{{ title }}</div>
            <div class="finance-celebration__text" v-if="text">{{ text }}</div>
            <div class="finance-celebration__hint" v-if="full && hint">{{ hint }}</div>
        </div>
        <button type="button" class="finance-celebration__action" v-if="actionText" @click.stop="emit('close', true)">{{ actionText }}</button>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, type Component } from 'vue';

import { DARK_PALETTE } from '@/consts/dark_palette.ts';

const FULL_DURATION = 1800;
const SHORT_DURATION = 2500;
const SHORT_DURATION_WITH_ACTION = 4000;
const COLORS = ['#d6f34c', '#ffffff', '#ff9dbb', '#ffc93c'];
const SHORT_COLORS = ['#d6f34c', '#2f4cc0', '#ff9dbb', '#ffc93c'];

const DARK_COLORS = [DARK_PALETTE.confettiBlue, DARK_PALETTE.confettiWhite, DARK_PALETTE.confettiPink, DARK_PALETTE.confettiYellow];

const props = defineProps<{
    full?: boolean;
    title: string;
    text?: string;
    hint?: string;
    actionText?: string;
    confetti?: boolean;
    still?: boolean;
    dark?: boolean;
    illustration?: Component;
    illustrationProps?: Record<string, unknown>;
}>();

const emit = defineEmits<{
    (e: 'close', byAction: boolean): void;
}>();

let timer = 0;

const pieces = computed(() => Array.from({ length: props.full ? 36 : 13 }, (_, index) => props.full ? {
    left: `${(index * 37) % 100}%`,
    background: (props.dark ? DARK_COLORS : COLORS)[index % 4],
    animationDelay: `${(index % 9) * 0.09}s`
} : {
    left: `${8 + index * 7}%`,
    background: (props.dark ? DARK_COLORS : SHORT_COLORS)[index % 4],
    animationDelay: `${(index % 5) * 0.06}s`
}));

// Esc closes the celebration and not the dialog under it.
function onKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape' && props.full) {
        event.stopPropagation();
        emit('close', false);
    }
}

onMounted(() => {
    const duration = props.full ? FULL_DURATION : (props.actionText ? SHORT_DURATION_WITH_ACTION : SHORT_DURATION);
    timer = window.setTimeout(() => emit('close', false), duration);
    window.addEventListener('keydown', onKeydown, true);
});

onBeforeUnmount(() => {
    window.clearTimeout(timer);
    window.removeEventListener('keydown', onKeydown, true);
});
</script>

<style scoped>
.finance-celebration {
    position: fixed;
    z-index: 100000;
    display: flex;
    overflow: hidden;
    align-items: center;
    cursor: pointer;
    font-family: 'Plus Jakarta Sans Variable', sans-serif;
}

.finance-celebration--full {
    inset: 0;
    flex-direction: column;
    justify-content: center;
    gap: 14px;
    padding: 24px;
    background: #2f4cc0;
    color: #fff;
    text-align: center;
    animation: finance-celebration-pop 300ms cubic-bezier(.2, .8, .3, 1.2);
}

.finance-celebration--short {
    inset-block-end: calc(88px + env(safe-area-inset-bottom));
    inset-inline: 12px;
    gap: 12px;
    max-width: 420px;
    margin-inline: auto;
    padding: 12px 16px;
    border-radius: 22px;
    background: #fff;
    color: #1b1a2e;
    box-shadow: 0 10px 30px rgba(27, 26, 46, .28);
    animation: finance-celebration-rise 240ms cubic-bezier(.2, .8, .3, 1.2);
}

.finance-celebration--short.finance-celebration--dark {
    border: 1px solid var(--ebk-dark-card-border);
    background: var(--ebk-dark-card);
    color: var(--ebk-dark-text);
}

.finance-celebration--full.finance-celebration--dark {
    background: var(--ebk-dark-celebration);
    color: var(--ebk-dark-text);
}

.finance-celebration--dark .finance-celebration__action {
    background: var(--ebk-dark-action);
    color: var(--ebk-dark-on-action);
}

.finance-celebration__texts {
    min-width: 0;
}

.finance-celebration--short .finance-celebration__texts {
    flex: 1;
}

.finance-celebration__title {
    font-family: 'Fredoka Variable', sans-serif;
    font-size: 18px;
    font-weight: 700;
}

.finance-celebration--full .finance-celebration__title {
    font-size: 34px;
}

.finance-celebration__text {
    font-size: 13px;
    font-weight: 600;
}

.finance-celebration--full .finance-celebration__text {
    font-size: 15px;
}

.finance-celebration__hint {
    margin-block-start: 14px;
    font-size: 13px;
    opacity: .85;
}

.finance-celebration__action {
    flex: none;
    width: auto; /* Framework7 makes buttons as wide as the row */
    min-height: 36px;
    padding: 0 14px;
    border: 0;
    border-radius: 999px;
    background: #d6f34c;
    color: #1b1a2e;
    font: inherit;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
}

.finance-celebration__confetti {
    position: absolute;
    inset: 0;
    pointer-events: none;
}

.finance-celebration__piece {
    position: absolute;
    top: -24px;
    width: 9px;
    height: 15px;
    border-radius: 3px;
    animation: finance-celebration-fall 1.7s linear both;
}

.finance-celebration--short .finance-celebration__piece {
    top: 0;
    width: 6px;
    height: 10px;
    animation: finance-celebration-sprinkle 1s ease-out both;
}

.finance-celebration--still {
    animation: none;
}

@keyframes finance-celebration-pop {
    from {
        opacity: 0;
        transform: scale(.9);
    }
}

@keyframes finance-celebration-rise {
    from {
        opacity: 0;
        transform: translateY(30px);
    }
}

@keyframes finance-celebration-fall {
    to {
        transform: translateY(110vh) rotate(540deg);
    }
}

@keyframes finance-celebration-sprinkle {
    from {
        transform: translateY(-12px);
    }

    to {
        opacity: 0;
        transform: translateY(90px) rotate(300deg);
    }
}

@media (prefers-reduced-motion: reduce) {
    .finance-celebration {
        animation: none;
    }

    .finance-celebration__confetti {
        display: none;
    }
}
</style>
