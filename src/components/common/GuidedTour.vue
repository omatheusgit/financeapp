<template>
    <div class="guided-tour-offer" :class="{ 'guided-tour--mobile': mobile }" role="region" :aria-label="tt('tour.offer')"
         v-if="store.phase === 'offer'">
        <finance-assistant character="coin" :size="48" v-if="withAssistant" />
        <p class="guided-tour__text">{{ tt('tour.offer') }}</p>
        <div class="guided-tour__actions">
            <button type="button" class="guided-tour__button" @click="store.finish('dismissed')">{{ tt('tour.later') }}</button>
            <button type="button" class="guided-tour__button guided-tour__button--main" @click="store.start()">{{ tt('tour.accept') }}</button>
        </div>
    </div>

    <div class="guided-tour" :class="{ 'guided-tour--mobile': mobile }" v-if="store.phase === 'running' && steps.length">
        <!-- the shade around the highlighted element; it takes the taps, so nothing is changed by the tour -->
        <div class="guided-tour__hole" :style="holeStyle" v-if="rect"></div>
        <div class="guided-tour__shade" v-else></div>

        <div ref="card" class="guided-tour__card" :class="place.sheet ? `guided-tour__card--${place.sheet}` : ''"
             :style="place.sheet ? undefined : { top: `${place.top}px`, left: `${place.left}px` }"
             role="dialog" aria-modal="true" aria-labelledby="guided-tour-text" tabindex="-1">
            <finance-assistant character="coin" :size="48" v-if="withAssistant" />
            <p id="guided-tour-text" class="guided-tour__text" aria-live="polite">{{ tt(text) }}</p>
            <span class="guided-tour__counter" v-if="!atEnd">{{ tt('tour.counter', { current: index + 1, total: steps.length }) }}</span>
            <div class="guided-tour__actions">
                <button type="button" class="guided-tour__button guided-tour__button--skip" @click="store.finish('dismissed')" v-if="!atEnd">{{ tt('tour.skip') }}</button>
                <button type="button" class="guided-tour__button" @click="go(index - 1)" v-if="index > 0">{{ tt('tour.back') }}</button>
                <button type="button" class="guided-tour__button guided-tour__button--main" @click="next">{{ atEnd ? tt('tour.done') : tt('tour.next') }}</button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue';

import FinanceAssistant from './FinanceAssistant.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTourStore } from '@/stores/tour.ts';

import { TOUR_END_TEXT, TOUR_STEPS, placeTourCard, unionRect, type TourPlacement, type TourRect, type TourStep } from '@/lib/tour.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';

const props = defineProps<{
    getPath: () => string;
    goHome: () => void;
    mobile?: boolean;
}>();

// How long the home may take to show its blocks before the tour starts without them.
const HOME_WAIT_MS = 5000;
const HOLE_PADDING = 6;

const { tt } = useI18n();

const store = useTourStore();
const card = useTemplateRef<HTMLElement>('card');

const platform = props.mobile ? 'mobile' : 'desktop';
const steps = ref<TourStep[]>([]);
const index = ref<number>(0);
const rect = ref<TourRect | null>(null);
const place = ref<TourPlacement>({ sheet: 'bottom', top: 0, left: 0 });
const withAssistant = ref<boolean>(true);

let timer = 0;

// one card per step and a last one that only says goodbye
const atEnd = computed<boolean>(() => index.value >= steps.value.length);
const text = computed<string>(() => steps.value[index.value]?.text ?? TOUR_END_TEXT[platform]);
const holeStyle = computed(() => rect.value ? {
    top: `${rect.value.top - HOLE_PADDING}px`,
    left: `${rect.value.left - HOLE_PADDING}px`,
    width: `${rect.value.width + 2 * HOLE_PADDING}px`,
    height: `${rect.value.height + 2 * HOLE_PADDING}px`
} : {});

function elementsOf(step: TourStep): HTMLElement[] {
    const selector = step.targets.map(target => `[data-tour="${target}"]`).join(',');

    // the phone keeps earlier pages in the document: only what is shown counts
    return Array.from(document.querySelectorAll<HTMLElement>(selector))
        .filter(element => !element.closest('.page-previous') && element.getClientRects().length > 0 && getComputedStyle(element).visibility !== 'hidden');
}

function measure(): void {
    const step = steps.value[index.value];
    const found = step ? unionRect(elementsOf(step).map(element => element.getBoundingClientRect())) : null;
    rect.value = found;

    const size = card.value ? { width: card.value.offsetWidth, height: card.value.offsetHeight } : null;
    const viewport = { width: window.innerWidth, height: window.innerHeight };

    if (found && size) {
        place.value = placeTourCard(found, size, viewport);
    } else if (size) {
        // the last card has nothing to point at: the middle of the screen
        place.value = { sheet: null, top: Math.max(12, (viewport.height - size.height) / 2), left: Math.max(12, (viewport.width - size.width) / 2) };
    }
}

function go(target: number): void {
    index.value = Math.max(0, target);
    const step = steps.value[index.value];

    if (step) {
        elementsOf(step)[0]?.scrollIntoView({ block: 'center', inline: 'nearest' });
    }

    nextTick(() => {
        measure();
        nextTick(() => card.value?.focus({ preventScroll: true }));
    });
}

function next(): void {
    if (atEnd.value) {
        store.finish('completed');
    } else {
        go(index.value + 1);
    }
}

function onHome(): boolean {
    return props.getPath() === '/';
}

// Goes to the home, waits for it to be drawn and keeps only the steps that have where to point.
function prepare(startedAt: number): void {
    if (store.phase !== 'starting') {
        return;
    }

    const all = TOUR_STEPS[platform];
    const shown = onHome() ? all.filter(step => elementsOf(step).length > 0) : [];

    if (shown.length < all.length && Date.now() - startedAt < HOME_WAIT_MS) {
        timer = window.setTimeout(() => prepare(startedAt), 200);
        return;
    }

    withAssistant.value = localStorage.getItem('ebk_companion_stashed') !== '1';
    steps.value = shown;
    store.run();
    go(0);
}

function onKeydown(event: KeyboardEvent): void {
    if (store.phase !== 'running') {
        return;
    }

    if (event.key === 'Escape') {
        event.stopPropagation();
        store.finish('dismissed');
    } else if (event.key === 'Tab' && card.value) {
        const buttons = Array.from(card.value.querySelectorAll('button'));
        const at = buttons.indexOf(document.activeElement as HTMLButtonElement);
        const to = event.shiftKey ? (at <= 0 ? buttons.length - 1 : at - 1) : (at + 1) % buttons.length;

        event.preventDefault();
        buttons[to]?.focus();
    }
}

let poll = 0;

// The page under the card keeps loading and can be resized; leaving the home ends the tour.
function follow(): void {
    if (store.phase !== 'idle' && (!isUserLogined() || !isUserUnlocked())) {
        store.reset();
    } else if (store.phase === 'running') {
        if (onHome()) {
            measure();
        } else {
            store.reset();
        }
    }
}

watch(() => store.phase, phase => {
    window.clearTimeout(timer);

    if (phase === 'offer') {
        withAssistant.value = localStorage.getItem('ebk_companion_stashed') !== '1';
    } else if (phase === 'starting') {
        if (!onHome()) {
            props.goHome();
        }

        prepare(Date.now());
    }
}, { immediate: true });

onMounted(() => {
    poll = window.setInterval(follow, 300);
    window.addEventListener('resize', measure);
    document.addEventListener('keydown', onKeydown, true);
});

onBeforeUnmount(() => {
    window.clearInterval(poll);
    window.clearTimeout(timer);
    window.removeEventListener('resize', measure);
    document.removeEventListener('keydown', onKeydown, true);
});
</script>

<style>
/* over the views and the loose assistant; the phone keeps its sheets and dialogs above it */
.guided-tour,
.guided-tour-offer {
    position: fixed;
    z-index: 6000;
    color: #1b1a2e;
}

.guided-tour {
    inset: 0;
}

.guided-tour__shade,
.guided-tour__hole {
    position: fixed;
}

.guided-tour__shade {
    inset: 0;
    background: rgba(12, 12, 20, .6);
}

.guided-tour__hole {
    border: 2px solid #fff;
    border-radius: 14px;
    box-shadow: 0 0 0 9999px rgba(12, 12, 20, .6);
    transition: top 200ms ease, left 200ms ease, width 200ms ease, height 200ms ease;
}

.guided-tour__card,
.guided-tour-offer {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
    box-sizing: border-box;
    width: min(340px, calc(100vw - 24px));
    padding: 14px 16px;
    border: 1px solid #e4e2ea;
    border-radius: 18px;
    background: #fff;
    box-shadow: 0 12px 32px rgba(27, 26, 46, .24);
    font-size: 14px;
    line-height: 1.45;
}

.guided-tour__card {
    position: fixed;
    outline: none;
}

.guided-tour__card--top,
.guided-tour__card--bottom {
    right: 12px;
    left: 12px;
    width: auto;
    max-height: calc(100vh - 24px);
    overflow-y: auto;
}

.guided-tour__card--top {
    top: calc(12px + env(safe-area-inset-top));
}

.guided-tour__card--bottom {
    bottom: calc(12px + env(safe-area-inset-bottom));
}

.guided-tour-offer {
    right: 24px;
    bottom: 24px;
}

.guided-tour-offer.guided-tour--mobile {
    right: 12px;
    bottom: calc(78px + env(safe-area-inset-bottom));
}

.guided-tour__text {
    flex: 1 1 180px;
    margin: 0;
    font-weight: 600;
}

.guided-tour__counter {
    flex: 1 0 100%;
    font-size: 12px;
    opacity: .7;
}

.guided-tour__actions {
    display: flex;
    flex: 1 0 100%;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
}

.guided-tour__actions .guided-tour__button {
    width: auto;
    min-height: 44px;
    margin: 0;
    padding: 0 16px;
    border: 0;
    border-radius: 22px;
    background: none;
    color: #2f4cc0;
    font: inherit;
    font-weight: 700;
    cursor: pointer;
}

.guided-tour__actions .guided-tour__button--skip {
    margin-inline-end: auto;
    padding: 0 4px;
}

.guided-tour__actions .guided-tour__button--main {
    background: #2f4cc0;
    color: #fff;
}

.dark .guided-tour__card,
.dark .guided-tour-offer,
body:has(.v-theme--dark) .guided-tour__card,
body:has(.v-theme--dark) .guided-tour-offer {
    border-color: #2a2a2f;
    background: #1b1d21;
    color: #e2e6ea;
}

.dark .guided-tour__actions .guided-tour__button,
body:has(.v-theme--dark) .guided-tour__actions .guided-tour__button {
    color: #8fc7ff;
}

.dark .guided-tour__actions .guided-tour__button--main,
body:has(.v-theme--dark) .guided-tour__actions .guided-tour__button--main {
    background: #8fc7ff;
    color: #1b1d21;
}

.dark .guided-tour__hole,
body:has(.v-theme--dark) .guided-tour__hole {
    border-color: #8fc7ff;
}

@media (prefers-reduced-motion: reduce) {
    .guided-tour__hole {
        transition: none;
    }
}

@media print {
    .guided-tour,
    .guided-tour-offer {
        display: none;
    }
}
</style>
