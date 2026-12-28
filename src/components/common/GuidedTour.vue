<template>
    <div class="guided-tour-offer" :class="{ 'guided-tour--mobile': mobile }" role="region" :aria-label="tt('tour.restart')"
         v-if="store.phase === 'offer'">
        <finance-assistant character="coin" :size="48" v-if="withAssistant" />
        <p class="guided-tour__text">{{ tt(manyPages ? 'tour.offer' : 'tour.offerShort') }}</p>
        <div class="guided-tour__actions">
            <button type="button" class="guided-tour__button" @click="decline">{{ tt('tour.later') }}</button>
            <button type="button" class="guided-tour__button" @click="acceptByPage" v-if="manyPages">{{ tt('tour.byPage') }}</button>
            <button type="button" class="guided-tour__button guided-tour__button--main" @click="store.start('all', 'offer')">{{ tt(manyPages ? 'tour.all' : 'tour.accept') }}</button>
        </div>
    </div>

    <div class="guided-tour" :class="{ 'guided-tour--mobile': mobile }" v-if="store.phase === 'running'">
        <!-- the shade around the highlighted element; it takes the taps, so nothing is changed by the tour -->
        <div class="guided-tour__hole" :style="holeStyle" v-if="rect && !loading"></div>
        <div class="guided-tour__shade" v-else></div>

        <div ref="card" class="guided-tour__card" :class="place.sheet ? `guided-tour__card--${place.sheet}` : ''"
             :style="place.sheet ? undefined : { top: `${place.top}px`, left: `${place.left}px` }"
             role="dialog" aria-modal="true" aria-labelledby="guided-tour-text" tabindex="-1" v-show="!loading">
            <finance-assistant character="coin" :size="48" v-if="withAssistant" />
            <p id="guided-tour-text" class="guided-tour__text" aria-live="polite">{{ tt(text) }}</p>
            <span class="guided-tour__counter" v-if="counter">{{ counter }}</span>
            <div class="guided-tour__actions">
                <button type="button" class="guided-tour__button guided-tour__button--skip" @click="leave" v-if="!atEnd">{{ tt(leaveText) }}</button>
                <button type="button" class="guided-tour__button" @click="back" v-if="index > 0 || pageIndex > 0">{{ tt('tour.back') }}</button>
                <button type="button" class="guided-tour__button guided-tour__button--main" @click="next">{{ tt(nextText) }}</button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, shallowRef, watch } from 'vue';

import FinanceAssistant from './FinanceAssistant.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTourStore } from '@/stores/tour.ts';

import { TOUR_END_TEXT, TOUR_PAGES, findTourPage, placeTourCard, tourHole, unionRect, type TourPage, type TourPlacement, type TourRect, type TourStep } from '@/lib/tour.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';

const props = defineProps<{
    getPath: () => string;
    goTo: (link: string) => void;
    mobile?: boolean;
}>();

// How long a screen may take to show what the steps point at, and when what is there is enough.
const PAGE_WAIT_MS = 5000;
const PARTIAL_WAIT_MS = 2500;
// A screen explains itself once it has been open for a moment.
const VISIT_DELAY_MS = 900;
// Dialogs, menus and sheets: no screen explains itself over them.
const BUSY = '.modal-in, .v-overlay--active:not(.v-tooltip)';

const { tt } = useI18n();

const store = useTourStore();
const card = useTemplateRef<HTMLElement>('card');

const platform = props.mobile ? 'mobile' : 'desktop';
const manyPages = TOUR_PAGES[platform].length > 1;

// shallow: the screens are compared with the ones of TOUR_PAGES
const pages = shallowRef<TourPage[]>([]);
const pageIndex = ref<number>(0);
const steps = ref<TourStep[]>([]);
const index = ref<number>(0);
const loading = ref<boolean>(false);
const rect = ref<TourRect | null>(null);
const place = ref<TourPlacement>({ sheet: 'bottom', top: 0, left: 0 });
const withAssistant = ref<boolean>(true);

let timer = 0;
let poll = 0;
let path = '';
let pathSince = 0;
// the screen that had nothing to point at, so it is not tried again until the person leaves it
let gaveUp = '';

const full = computed<boolean>(() => store.request.kind === 'all');
// the whole tour, and the home of the first login, end with a card that only says goodbye
const hasEnd = computed<boolean>(() => full.value || store.request.from === 'offer');
const isLastPage = computed<boolean>(() => pageIndex.value >= pages.value.length - 1);
const atEnd = computed<boolean>(() => index.value >= steps.value.length);
const isLast = computed<boolean>(() => atEnd.value || (!hasEnd.value && index.value === steps.value.length - 1));
const text = computed<string>(() => steps.value[index.value]?.text ?? TOUR_END_TEXT[platform]);
const counter = computed<string>(() => {
    if (atEnd.value) {
        return '';
    }

    const parts: string[] = [];

    if (pages.value.length > 1) {
        parts.push(`${tt(pages.value[pageIndex.value]!.title)} · ${tt('tour.screen', { current: pageIndex.value + 1, total: pages.value.length })}`);
    }

    if (steps.value.length > 1) {
        parts.push(tt('tour.counter', { current: index.value + 1, total: steps.value.length }));
    }

    return parts.join(' · ');
});
const leaveText = computed<string>(() => {
    if (store.request.from === 'visit') {
        return 'tour.never';
    }

    if (full.value) {
        return manyPages ? 'tour.quit' : 'tour.skip';
    }

    return store.request.from === 'offer' ? 'tour.skip' : 'tour.close';
});
const nextText = computed<string>(() => {
    if (atEnd.value) {
        return 'tour.done';
    }

    return isLast.value ? 'tour.gotIt' : 'tour.next';
});
const holeStyle = computed(() => {
    if (!rect.value) {
        return {};
    }

    const hole = tourHole(rect.value, { width: window.innerWidth, height: window.innerHeight });

    return { top: `${hole.top}px`, left: `${hole.left}px`, width: `${hole.width}px`, height: `${hole.height}px` };
});

function elementsOf(step: TourStep): HTMLElement[] {
    const selector = step.targets.map(target => `[data-tour="${target}"]`).join(',');

    // the phone keeps earlier pages in the document: only what is shown counts
    return Array.from(document.querySelectorAll<HTMLElement>(selector))
        .filter(element => !element.closest('.page-previous, .navbar-previous') && element.getClientRects().length > 0 && getComputedStyle(element).visibility !== 'hidden');
}

function measure(): void {
    if (loading.value) {
        return;
    }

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

function show(target: number): void {
    index.value = Math.max(0, target);
    loading.value = false;
    const step = steps.value[index.value];

    if (step) {
        elementsOf(step)[0]?.scrollIntoView({ block: 'center', inline: 'nearest' });
    }

    nextTick(() => {
        measure();
        nextTick(() => card.value?.focus({ preventScroll: true }));
    });
}

// Goes to a screen, waits for it to be drawn and keeps the steps that have where to point. A
// screen with none is jumped over in the direction of travel.
function openPage(target: number, direction: 1 | -1, startedAt?: number): void {
    window.clearTimeout(timer);

    const page = pages.value[target];

    if (!page) {
        finish(true);
        return;
    }

    const here = findTourPage(platform, props.getPath()) === page;

    if (startedAt === undefined) {
        pageIndex.value = target;
        loading.value = true;

        if (!here) {
            props.goTo(page.link ?? page.path);
        }

        timer = window.setTimeout(() => openPage(target, direction, Date.now()), 100);
        return;
    }

    const found = here ? page.steps.filter(step => elementsOf(step).length > 0) : [];
    const waited = Date.now() - startedAt;

    if (waited < PAGE_WAIT_MS && found.length < page.steps.length && !(found.length && waited >= PARTIAL_WAIT_MS)) {
        timer = window.setTimeout(() => openPage(target, direction, startedAt), 200);
        return;
    }

    if (!found.length) {
        if (full.value && target + direction >= 0) {
            openPage(target + direction, direction);
        } else {
            gaveUp = page.path;
            store.stop();
        }

        return;
    }

    steps.value = found;
    show(direction === 1 ? 0 : found.length - 1);
}

function seenSoFar(): string[] {
    return pages.value.slice(0, pageIndex.value + 1).map(page => page.key);
}

function finish(completed: boolean): void {
    const { from } = store.request;

    // a screen explaining itself is not an answer to the offer: only the screen is remembered
    if (from !== 'visit') {
        store.save(completed ? 'completed' : 'dismissed', from === 'offer' && full.value && manyPages ? 'auto' : undefined);
    }

    store.markSeen(completed && full.value ? pages.value.map(page => page.key) : seenSoFar());
    store.stop();
}

function leave(): void {
    if (store.request.from === 'visit') {
        store.save('dismissed', 'off');
    }

    finish(false);
}

function back(): void {
    if (index.value > 0) {
        show(index.value - 1);
    } else {
        openPage(pageIndex.value - 1, -1);
    }
}

function next(): void {
    if (atEnd.value || (isLast.value && isLastPage.value)) {
        finish(true);
    } else if (index.value < steps.value.length - 1 || (isLastPage.value && hasEnd.value)) {
        show(index.value + 1);
    } else {
        openPage(pageIndex.value + 1, 1);
    }
}

function decline(): void {
    store.save('dismissed', 'off');
    store.stop();
}

function acceptByPage(): void {
    store.save('completed', 'auto');
    store.start('page', 'offer');
}

function begin(): void {
    const current = findTourPage(platform, props.getPath());
    const home = TOUR_PAGES[platform][0]!;

    if (store.request.kind === 'all') {
        pages.value = [...TOUR_PAGES[platform]];
    } else if (store.request.from === 'offer') {
        pages.value = [home];
    } else {
        // asked to explain a screen that has no steps: show everything instead
        pages.value = current ? [current] : [...TOUR_PAGES[platform]];
    }

    withAssistant.value = localStorage.getItem('ebk_companion_stashed') !== '1';
    steps.value = [];
    index.value = 0;
    rect.value = null;
    store.run();
    openPage(0, 1);
}

function onKeydown(event: KeyboardEvent): void {
    if (store.phase !== 'running') {
        return;
    }

    if (event.key === 'Escape') {
        event.stopPropagation();
        finish(false);
    } else if (event.key === 'Tab' && card.value) {
        const buttons = Array.from(card.value.querySelectorAll('button'));
        const at = buttons.indexOf(document.activeElement as HTMLButtonElement);
        const to = event.shiftKey ? (at <= 0 ? buttons.length - 1 : at - 1) : (at + 1) % buttons.length;

        event.preventDefault();
        buttons[to]?.focus();
    }
}

// On the first visit of a screen, for who asked to learn the app that way.
function explainOnVisit(): void {
    const page = findTourPage(platform, path);

    if (!page || page.path === gaveUp || store.mode !== 'auto' || store.seenPages.includes(page.key)) {
        return;
    }

    if (Date.now() - pathSince >= VISIT_DELAY_MS && !document.querySelector(BUSY)) {
        store.start('page', 'visit');
    }
}

// The page under the card keeps loading and can be resized; leaving it ends the tour.
function follow(): void {
    if (!isUserLogined() || !isUserUnlocked()) {
        if (store.loaded || store.phase !== 'idle') {
            store.reset();
        }

        return;
    }

    const current = props.getPath();

    if (current !== path) {
        path = current;
        pathSince = Date.now();
        gaveUp = '';
    }

    if (!store.loaded) {
        store.load();
    } else if (store.phase === 'idle') {
        explainOnVisit();
    } else if (store.phase === 'running' && !loading.value) {
        if (findTourPage(platform, current) === pages.value[pageIndex.value]) {
            measure();
        } else {
            store.stop();
        }
    }
}

watch(() => store.phase, phase => {
    if (phase === 'offer') {
        withAssistant.value = localStorage.getItem('ebk_companion_stashed') !== '1';
    } else if (phase === 'starting') {
        begin();
    } else if (phase === 'idle') {
        window.clearTimeout(timer);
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
    box-sizing: border-box;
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
