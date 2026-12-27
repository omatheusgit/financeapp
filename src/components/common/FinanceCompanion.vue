<template>
    <div class="finance-companion" :class="[`finance-companion--${side}`, { 'finance-companion--away': away, 'finance-companion--stashed': stashed }]"
         :style="{ bottom: `${bottom}px` }" v-if="area">
        <div class="finance-companion__balloon" role="status" v-if="open && alert && !stashed"
             @mouseenter="pauseClose" @mouseleave="scheduleClose" @focusin="pauseClose">
            <button type="button" class="finance-companion__close" :aria-label="tt('companion.close')" @click="open = false">×</button>
            <div>{{ message }}</div>
            <button type="button" class="finance-companion__keep" @click="stash(true)">{{ tt('companion.keep') }}</button>
        </div>

        <button type="button" class="finance-companion__tab" :aria-label="tt('companion.bringBack')" @click="stash(false)" v-if="stashed"></button>
        <button type="button" class="finance-companion__pet" :aria-label="label" :style="{ transform: `translateX(${walk}px)` }"
                @click="onTap" @pointerdown="onPointerDown" @pointerup="onPointerUp" v-else>
            <finance-assistant ref="pet" :key="area.character" :character="area.character" :mood="alert ? 'attention' : 'normal'" :size="size" />
        </button>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';

import FinanceAssistant from './FinanceAssistant.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { getCompanionAlert, getCompanionArea, type CompanionArea } from '@/lib/companion.ts';
import { getMoodTextKey, getReasonTextKey } from '@/lib/finance/insights.ts';
import { isEnableAnimate } from '@/lib/settings.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';

const props = defineProps<{
    getPath: () => string;
    mobile?: boolean;
}>();

const STASH_KEY = 'ebk_companion_stashed';
const SIDE_KEY = 'ebk_companion_side';
const SAID_KEY = 'ebk_companion_said';

// Forms, sheets, dialogs, menus, a swiped row and sorting: it gets out of the way.
const BUSY = '.modal-in, .v-overlay--active:not(.v-tooltip), .swipeout-opened, .sortable-enabled';
const TYPING = 'input, textarea, select, [contenteditable="true"]';

const { tt } = useI18n();

const insightsStore = useFinanceInsightsStore();
const pet = useTemplateRef<InstanceType<typeof FinanceAssistant>>('pet');

const size = props.mobile ? 48 : 56;
const step = props.mobile ? 40 : 120;

const area = ref<CompanionArea | null>(null);
const side = ref<'left' | 'right'>((localStorage.getItem(SIDE_KEY) as 'left' | 'right' | null) ?? (props.mobile ? 'left' : 'right'));
const stashed = ref<boolean>(localStorage.getItem(STASH_KEY) === '1' || window.innerHeight < 500);
const bottom = ref<number>(props.mobile ? 8 : 24);
const busy = ref<boolean>(false);
const scrolling = ref<boolean>(false);
const open = ref<boolean>(false);
const walk = ref<number>(0);

let poll = 0;
let scrollTimer = 0;
let closeTimer = 0;
let walkTimer = 0;
let lastPath = '';
let downX = 0;
let dragged = false;

const away = computed<boolean>(() => busy.value || scrolling.value);
const alert = computed(() => area.value ? getCompanionAlert(insightsStore.daily, area.value) : null);
const message = computed<string>(() => {
    if (!alert.value || !insightsStore.daily) {
        return '';
    }

    return `${tt(getMoodTextKey(insightsStore.daily.mood))}: ${tt(getReasonTextKey(alert.value), { count: alert.value.count })}`;
});
const label = computed<string>(() => {
    const name = area.value ? tt(`companion.${area.value.character}`) : '';
    return message.value ? `${name}: ${message.value}` : name;
});

function canMove(): boolean {
    return isEnableAnimate() && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function pauseClose(): void {
    window.clearTimeout(closeTimer);
}

function scheduleClose(): void {
    pauseClose();
    closeTimer = window.setTimeout(() => open.value = false, 6000);
}

function showBalloon(): void {
    open.value = true;
    scheduleClose();
}

// On its own it speaks only about a problem, once a day for each subject.
function speakOnce(): void {
    if (!alert.value || away.value || stashed.value) {
        return;
    }

    const said = `${new Date().toDateString()} ${alert.value.kind}`;
    const list = (localStorage.getItem(SAID_KEY) ?? '').split('|').filter(item => item.startsWith(new Date().toDateString()));

    if (!list.includes(said)) {
        localStorage.setItem(SAID_KEY, [...list, said].join('|'));
        showBalloon();
    }
}

function update(): void {
    const path = isUserLogined() && isUserUnlocked() ? props.getPath() : '';

    if (path !== lastPath) {
        lastPath = path;
        area.value = path ? getCompanionArea(path) : null;
        open.value = false;
        walk.value = 0;

        if (area.value && !insightsStore.loaded) {
            insightsStore.loadDailyInsights();
        }
    }

    const focused = !!document.activeElement?.matches(TYPING);
    busy.value = focused || !!document.querySelector(BUSY);

    if (props.mobile) {
        const bar = document.querySelector<HTMLElement>('.page-current > .toolbar-bottom');
        bottom.value = 8 + (bar?.offsetHeight ?? 0);
    }

    // Room at the end of the page, so that the last row is never under it. Not on the computer
    // home, which fits the window without scrolling.
    document.body.classList.toggle('has-companion', !!area.value && !stashed.value && (!!props.mobile || path !== '/'));
    speakOnce();
}

function onScroll(event: Event): void {
    if (event.target instanceof Element && event.target.closest('.finance-companion')) {
        return;
    }

    scrolling.value = true;
    open.value = false;
    window.clearTimeout(scrollTimer);
    scrollTimer = window.setTimeout(() => scrolling.value = false, 600);
}

function onKeydown(event: KeyboardEvent): void {
    if (event.key === 'Escape') {
        open.value = false;
    }
}

function onOutside(event: Event): void {
    if (open.value && event.target instanceof Element && !event.target.closest('.finance-companion')) {
        open.value = false;
    }
}

function stash(value: boolean): void {
    stashed.value = value;
    open.value = false;
    localStorage.setItem(STASH_KEY, value ? '1' : '0');
}

function onPointerDown(event: PointerEvent): void {
    downX = event.clientX;
    dragged = false;
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
}

// Dragging moves it to the other corner; out of the side edge puts it away.
function onPointerUp(event: PointerEvent): void {
    if (Math.abs(event.clientX - downX) < 40) {
        return;
    }

    dragged = true;

    if (event.clientX < 12 || event.clientX > window.innerWidth - 12) {
        stash(true);
        return;
    }

    side.value = event.clientX < window.innerWidth / 2 ? 'left' : 'right';
    localStorage.setItem(SIDE_KEY, side.value);
}

function onTap(): void {
    if (dragged) {
        dragged = false;
        return;
    }

    pet.value?.poke();

    if (alert.value) {
        showBalloon();
    }
}

// Now and then it takes a few steps along the bottom edge and comes back.
function scheduleWalk(): void {
    walkTimer = window.setTimeout(() => {
        if (canMove() && !away.value && !open.value && !document.hidden) {
            walk.value = side.value === 'left' ? step : -step;
            window.setTimeout(() => walk.value = 0, 1400);
        }

        scheduleWalk();
    }, 20000 + Math.random() * 10000);
}

onMounted(() => {
    poll = window.setInterval(update, 300);
    scheduleWalk();
    document.addEventListener('scroll', onScroll, true);
    document.addEventListener('keydown', onKeydown);
    document.addEventListener('pointerdown', onOutside, true);
});

onBeforeUnmount(() => {
    window.clearInterval(poll);
    window.clearTimeout(walkTimer);
    window.clearTimeout(scrollTimer);
    pauseClose();
    document.removeEventListener('scroll', onScroll, true);
    document.removeEventListener('keydown', onKeydown);
    document.removeEventListener('pointerdown', onOutside, true);
    document.body.classList.remove('has-companion');
});
</script>

<style>
.finance-companion {
    position: fixed;
    z-index: 900; /* under the dialogs of both interfaces */
    display: flex;
    flex-direction: column;
    gap: 8px;
    pointer-events: none;
    transition: transform 160ms ease;
}

.finance-companion--left {
    left: 8px;
    align-items: flex-start;
}

.finance-companion--right {
    right: 24px;
    align-items: flex-end;
}

.finance-companion--away {
    transform: translateY(160px);
    visibility: hidden;
    transition: transform 160ms ease, visibility 0s 160ms;
}

.finance-companion > * {
    pointer-events: auto;
}

.finance-companion button {
    width: auto;
    margin: 0;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
    cursor: pointer;
}

.finance-companion .finance-companion__pet {
    display: flex;
    min-width: 44px;
    min-height: 44px;
    padding: 0;
    touch-action: none;
    transition: transform 1.2s cubic-bezier(.2, .8, .2, 1);
}

.finance-companion--stashed.finance-companion--left {
    left: 0;
}

.finance-companion--stashed.finance-companion--right {
    right: 0;
}

/* a 14 px tab on the edge, with a 44 px touch area */
.finance-companion .finance-companion__tab {
    position: relative;
    width: 44px;
    height: 44px;
    padding: 0;
}

.finance-companion__tab::before {
    content: '';
    position: absolute;
    inset-block: 6px;
    left: 0;
    width: 14px;
    border-radius: 0 10px 10px 0;
    background: #2f4cc0;
}

.finance-companion--right .finance-companion__tab::before {
    right: 0;
    left: auto;
    border-radius: 10px 0 0 10px;
}

.finance-companion__balloon {
    position: relative;
    max-width: 230px;
    padding: 12px 30px 8px 14px;
    border: 1px solid #e4e2ea;
    border-radius: 16px;
    background: #fff;
    color: #1b1a2e;
    box-shadow: 0 8px 24px rgba(27, 26, 46, .18);
    font-size: 13px;
    font-weight: 700;
    line-height: 1.4;
}

.dark .finance-companion__balloon,
body:has(.v-theme--dark) .finance-companion__balloon {
    border-color: #2a2a2f;
    background: #1b1d21;
    color: #e2e6ea;
}

.finance-companion .finance-companion__close {
    position: absolute;
    top: 2px;
    right: 2px;
    width: 28px;
    height: 28px;
    padding: 0;
    font-size: 18px;
    line-height: 1;
}

.finance-companion .finance-companion__keep {
    display: block;
    min-height: 28px;
    margin-top: 2px;
    padding: 0;
    color: #2f4cc0;
    font-size: 13px;
}

.dark .finance-companion .finance-companion__keep,
body:has(.v-theme--dark) .finance-companion .finance-companion__keep {
    color: #8fc7ff;
}

.has-companion .page > .page-content::after {
    content: '';
    display: block;
    height: 64px !important;
}

.has-companion .v-main::after {
    content: '';
    display: block;
    height: 80px;
}

@media (prefers-reduced-motion: reduce) {
    .finance-companion,
    .finance-companion .finance-companion__pet {
        transition: none;
    }
}

@media print {
    .finance-companion {
        display: none;
    }
}
</style>
