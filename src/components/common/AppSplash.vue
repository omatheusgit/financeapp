<template>
    <!-- On top of the app while it loads underneath. Decoration only: the keyboard stays with the page. -->
    <div class="app-splash" :class="{ 'app-splash--leaving': leaving }" aria-hidden="true" @click="close" v-if="visible">
        <finance-crew :size="size" />
        <div class="app-splash__name">{{ tt('global.app.title') }}</div>
    </div>
</template>

<script setup lang="ts">
import FinanceCrew from './FinanceCrew.vue';

import { ref, onBeforeUnmount } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { ASSISTANT_CHARACTERS } from '@/lib/assistant_art.ts';

const emit = defineEmits<{
    (e: 'leaving'): void;
}>();

// It starts to fade at 620 ms and is gone at 800 ms, the limit of docs/design/ux-vida.md.
const FADE_AT: number = 620;
const CLOSE_AT: number = 800;

const { tt } = useI18n();

// all side by side, also on a narrow phone
const size: number = Math.min(96, Math.floor((window.innerWidth - 80) / ASSISTANT_CHARACTERS.length));

const visible = ref<boolean>(true);
const leaving = ref<boolean>(false);

function leave(): void {
    if (!leaving.value) {
        leaving.value = true;
        emit('leaving');
    }
}

function close(): void {
    leave();
    visible.value = false;
    stop();
}

const fadeTimer = window.setTimeout(leave, FADE_AT);
const closeTimer = window.setTimeout(close, CLOSE_AT);

function stop(): void {
    window.clearTimeout(fadeTimer);
    window.clearTimeout(closeTimer);
    window.removeEventListener('keydown', close);
}

// Whoever starts to type wants the screen, the same as whoever clicks.
window.addEventListener('keydown', close);

onBeforeUnmount(stop);
</script>

<style scoped>
.app-splash {
    position: fixed;
    z-index: 100001; /* over the celebration and every message */
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 24px;
    background: #2f4cc0;
    color: #fff;
    cursor: pointer;
}

:global(.v-theme--dark .app-splash),
:global(:root.dark .app-splash) {
    background: var(--ebk-dark-celebration);
    color: var(--ebk-dark-text);
}

.app-splash__name {
    font-family: 'Fredoka Variable', sans-serif;
    font-size: 40px;
    font-weight: 700;
    line-height: 1;
}

.app-splash--leaving {
    opacity: 0;
    transition: opacity 180ms ease;
    pointer-events: none;
}

/* the crew drops into place, one after the other */
.app-splash :deep(.finance-crew) {
    gap: 12px;
}

.app-splash :deep(.finance-crew__member) {
    animation: app-splash-drop 240ms cubic-bezier(.2, .8, .3, 1.2) backwards;
}

.app-splash :deep(.finance-crew__member:nth-child(2)) { animation-delay: 30ms; }
.app-splash :deep(.finance-crew__member:nth-child(3)) { animation-delay: 60ms; }
.app-splash :deep(.finance-crew__member:nth-child(4)) { animation-delay: 90ms; }
.app-splash :deep(.finance-crew__member:nth-child(5)) { animation-delay: 120ms; }
.app-splash :deep(.finance-crew__member:nth-child(6)) { animation-delay: 150ms; }

.app-splash__name {
    animation: app-splash-drop 240ms cubic-bezier(.2, .8, .3, 1.2) 150ms backwards;
}

@keyframes app-splash-drop {
    from {
        opacity: 0;
        transform: translateY(-48px) scale(0.9);
    }
}
</style>
