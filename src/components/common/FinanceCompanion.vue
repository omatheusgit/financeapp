<template>
    <div class="finance-companion" :class="[`finance-companion--${side}`, { 'finance-companion--mobile': mobile, 'finance-companion--below': below, 'finance-companion--dragging': dragging, 'finance-companion--away': away, 'finance-companion--stashed': stashed }]"
         :style="position" v-if="area">
        <div class="finance-companion__balloon" role="status" v-if="open && balloonText && !stashed"
             @mouseenter="pauseClose" @mouseleave="scheduleClose" @focusin="pauseClose">
            <span>{{ balloonText }}</span>
            <button type="button" class="finance-companion__keep" @click="stash(true)">{{ tt('companion.keep') }}</button>
            <button type="button" class="finance-companion__close" :aria-label="tt('companion.close')" @click="open = false">×</button>
        </div>

        <button type="button" class="finance-companion__tab" :aria-label="tt('companion.bringBack')" @click="stash(false)" v-if="stashed"></button>
        <button type="button" class="finance-companion__pet" :aria-label="label" :style="{ transform: `translateX(${walk}px)` }"
                @click="onTap" @pointerdown="onPointerDown" @pointermove="onPointerMove" @pointerup="onPointerUp"
                @pointercancel="onPointerCancel" @contextmenu.prevent v-else>
            <finance-assistant ref="pet" :key="area.character" :character="area.character" :mood="napping ? 'empty' : alert ? 'attention' : 'normal'" :size="size" />
        </button>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue';

import FinanceAssistant from './FinanceAssistant.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useFinanceAchievementsStore } from '@/stores/financeAchievements.ts';
import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { getAchievementNews, getNewsText } from '@/lib/announce_rules.ts';
import { setAnnounceTranslator } from '@/lib/announce_saved.ts';
import { getCompanionAlert, getCompanionArea, placeSpot, type CompanionArea, type Spot } from '@/lib/companion.ts';
import { drawReaction, playReaction, DROP_REACTIONS, TAP_REACTIONS, type Reaction } from '@/lib/companion_reactions.ts';
import { getMoodTextKey, getReasonTextKey } from '@/lib/finance/insights.ts';
import logger from '@/lib/logger.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { isEnableAnimate } from '@/lib/settings.ts';
import { isUserLogined, isUserUnlocked } from '@/lib/userstate.ts';

const props = defineProps<{
    getPath: () => string;
    mobile?: boolean;
}>();

const STASH_KEY = 'ebk_companion_stashed';
const SIDE_KEY = 'ebk_companion_side';
const SPOT_KEY = 'ebk_companion_spot';
const SAID_KEY = 'ebk_companion_said';

// Forms, sheets, dialogs, menus, a swiped row, sorting and a screen that already shows an
// assistant of its own: it gets out of the way.
const BUSY = '.modal-in, .v-overlay--active:not(.v-tooltip), .swipeout-opened, .sortable-enabled, .guided-tour, .guided-tour-offer, [data-own-assistant]';
const TYPING = 'input, textarea, select, [contenteditable="true"]';

const { tt, formatAmountToLocalizedNumeralsWithCurrency } = useI18n();

const settingsStore = useSettingsStore();
const userStore = useUserStore();

setAnnounceTranslator((key, values) => tt(key, values ?? {}), cents => settingsStore.appSettings.showAmountInHomePage
    ? formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), userStore.currentUserDefaultCurrency)
    : null);

const insightsStore = useFinanceInsightsStore();
const achievementsStore = useFinanceAchievementsStore();
const pet = useTemplateRef<InstanceType<typeof FinanceAssistant>>('pet');

const size = props.mobile ? 48 : 56;
const step = props.mobile ? 40 : 120;

function loadSpot(): Spot {
    try {
        const saved = JSON.parse(localStorage.getItem(SPOT_KEY) ?? '') as Partial<Spot>;

        if (Number.isFinite(saved.x) && Number.isFinite(saved.lift)) {
            return saved as Spot;
        }
    } catch {
        // nothing saved yet
    }

    return { x: 8, lift: 8 };
}

const area = ref<CompanionArea | null>(null);
// the computer keeps it in one of the two bottom corners; on the phone it is left wherever it is dragged
const corner = ref<'left' | 'right'>((localStorage.getItem(SIDE_KEY) as 'left' | 'right' | null) ?? 'right');
const spot = ref<Spot>(loadSpot());
const screen = ref({ width: window.innerWidth, height: window.innerHeight, bar: 0 });
const dragging = ref<boolean>(false);
const stashed = ref<boolean>(localStorage.getItem(STASH_KEY) === '1' || window.innerHeight < 500);
const busy = ref<boolean>(false);
const scrolling = ref<boolean>(false);
const open = ref<boolean>(false);
// what it says when it is not the reason of the day, such as a new achievement
const notice = ref<string>('');
const walk = ref<number>(0);
const napping = ref<boolean>(false);

let poll = 0;
let scrollTimer = 0;
let closeTimer = 0;
let walkTimer = 0;
let lastPath = '';
let downX = 0;
let downY = 0;
let grabX = 0;
let grabY = 0;
let pressed = false;
let dragged = false;
let running: Animation[] = [];
let lastReaction: Reaction | undefined;
let taps: number[] = [];
let holdTimer = 0;
let napTimer = 0;
// the last moments of a drag, to tell a throw from a drop
let trail: { at: number, x: number, y: number }[] = [];

const place = computed(() => placeSpot(spot.value, screen.value, size));
const side = computed<'left' | 'right'>(() => {
    if (!props.mobile) {
        return corner.value;
    }

    return place.value.x + size / 2 < screen.value.width / 2 ? 'left' : 'right';
});
// near the top there is no room for the balloon above it
const below = computed<boolean>(() => !!props.mobile && !stashed.value && screen.value.height - place.value.bottom - size < 150);
const position = computed<Record<string, string>>(() => {
    if (!props.mobile) {
        return { bottom: '24px' };
    }

    const { x, bottom } = place.value;
    const inset = stashed.value ? 0 : side.value === 'left' ? x : screen.value.width - x - size;

    const style: Record<string, string> = { [side.value]: `${inset}px`, '--companion-inset': `${inset}px` };

    if (below.value) {
        style['top'] = `${screen.value.height - bottom - size}px`;
    } else {
        style['bottom'] = `${bottom}px`;
    }

    return style;
});

const away = computed<boolean>(() => busy.value || scrolling.value);
const alert = computed(() => area.value ? getCompanionAlert(insightsStore.daily, area.value) : null);
const message = computed<string>(() => {
    if (!alert.value || !insightsStore.daily) {
        return '';
    }

    return `${tt(getMoodTextKey(insightsStore.daily.mood))}: ${tt(getReasonTextKey(alert.value), { count: alert.value.count })}`;
});
const balloonText = computed<string>(() => notice.value || message.value);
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

function showBalloon(text = ''): void {
    notice.value = text;
    open.value = true;
    scheduleClose();
}

// Achievements found without an action of the user are told once, on the computer only.
function speakNews(): void {
    const news = achievementsStore.data ? getAchievementNews(achievementsStore.data) : null;

    if (props.mobile || !news || !area.value || !insightsStore.loaded || open.value || away.value || stashed.value
        || document.hidden || document.querySelector('.finance-celebration')) {
        return;
    }

    // claimed first: another device may have told it already
    achievementsStore.claim(news.keys).then(marked => {
        if (marked.length) {
            showBalloon(getNewsText(news, (key, values) => tt(key, values)));
        }
    });
}

// On its own it speaks about a problem, once a day for each subject.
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
        stopReaction();

        if (area.value && !insightsStore.loaded) {
            insightsStore.loadDailyInsights();
        }
    }

    // the first load records what was earned before this feature, so it comes before any payment
    if (path && !achievementsStore.requested) {
        achievementsStore.loadAchievements().catch(error => logger.warn('failed to load the achievements', error));
    }

    const focused = !!document.activeElement?.matches(TYPING);
    busy.value = focused || !!document.querySelector(BUSY);

    if (props.mobile) {
        const bar = document.querySelector<HTMLElement>('.page-current > .toolbar-bottom');
        screen.value = { width: window.innerWidth, height: window.innerHeight, bar: bar?.offsetHeight ?? 0 };
    }

    // The computer home fits the window without scrolling: a corridor there would hide its bottom
    // row, so the home layout has to make room for it first.
    document.body.classList.toggle('has-companion', !!area.value && !stashed.value && (!!props.mobile || path !== '/'));
    speakOnce();
    speakNews();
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

function stopReaction(): void {
    window.clearTimeout(napTimer);
    napping.value = false;
    running.forEach(animation => animation.cancel());
    running = [];
}

// Phone only: it answers being tapped, held, dragged and thrown.
function react(name: Reaction): void {
    const host = pet.value?.$el.parentElement as HTMLElement | null | undefined;

    stopReaction();

    if (!host || !canMove()) {
        return;
    }

    lastReaction = name;
    running = playReaction(name, { host, size });

    if (name === 'nap') {
        napping.value = true;
        napTimer = window.setTimeout(() => react('startle'), 2200);
    }
}

function onPointerDown(event: PointerEvent): void {
    const target = event.currentTarget as HTMLElement;
    const box = target.getBoundingClientRect();

    downX = event.clientX;
    downY = event.clientY;
    grabX = event.clientX - box.left;
    grabY = event.clientY - box.top;
    pressed = true;
    dragged = false;
    target.setPointerCapture(event.pointerId);
    trail = [];
    window.clearTimeout(holdTimer);

    if (props.mobile) {
        holdTimer = window.setTimeout(() => {
            if (pressed && !dragged) {
                dragged = true; // so that letting go is not a tap
                react('pet');
            }
        }, 550);
    }
}

// On the phone it follows the finger.
function onPointerMove(event: PointerEvent): void {
    if (!props.mobile || !pressed || (!dragging.value && Math.hypot(event.clientX - downX, event.clientY - downY) < 8)) {
        return;
    }

    if (!dragging.value) {
        window.clearTimeout(holdTimer);
        react('held');
    }

    dragging.value = true;
    dragged = true;
    open.value = false;
    walk.value = 0;
    trail = [...trail, { at: performance.now(), x: event.clientX, y: event.clientY }].slice(-6);

    const { height, bar } = screen.value;
    spot.value = { x: event.clientX - grabX, lift: height - bar - (event.clientY - grabY) - size };
}

// Let go on the side edge and it is put away; on the computer, dragging moves it to the other corner.
function onPointerUp(event: PointerEvent): void {
    const moved = props.mobile ? dragging.value : Math.abs(event.clientX - downX) >= 40;

    pressed = false;
    dragging.value = false;
    window.clearTimeout(holdTimer);

    if (!moved) {
        return;
    }

    dragged = true;

    const off = event.clientX < 12 || event.clientX > window.innerWidth - 12;

    if (props.mobile) {
        keepSpot();
    }

    if (off) {
        stopReaction();
        stash(true);
    } else if (props.mobile) {
        const [first, last] = [trail[0], trail[trail.length - 1]];
        const thrown = !!first && !!last && last.at > first.at && performance.now() - last.at < 80
            && Math.hypot(last.x - first.x, last.y - first.y) / (last.at - first.at) > 1.1;
        react(thrown ? 'dizzy' : drawReaction(DROP_REACTIONS, lastReaction, !!alert.value));
    } else {
        corner.value = event.clientX < window.innerWidth / 2 ? 'left' : 'right';
        localStorage.setItem(SIDE_KEY, corner.value);
    }
}

function onPointerCancel(): void {
    pressed = false;
    window.clearTimeout(holdTimer);

    if (dragging.value) {
        stopReaction();
        dragging.value = false;
        keepSpot();
    }
}

// what is saved is where it is drawn, so that dragging past an edge leaves no dead travel
function keepSpot(): void {
    const { x, bottom } = place.value;
    spot.value = { x, lift: bottom - screen.value.bar };
    localStorage.setItem(SPOT_KEY, JSON.stringify(spot.value));
}

function onTap(): void {
    if (dragged) {
        dragged = false;
        return;
    }

    if (props.mobile) {
        const now = performance.now();
        taps = [...taps.filter(at => now - at < 1800), now];

        if (taps.length >= 5) {
            taps = [];
            react('enough');
        } else {
            react(drawReaction(TAP_REACTIONS, lastReaction, !!alert.value));
        }
    } else {
        pet.value?.poke();
    }

    const count = achievementsStore.data?.count ?? 0;

    if (alert.value) {
        showBalloon();
    } else if (count > 0 && lastPath.startsWith('/finance/achievements')) {
        showBalloon(count === 1 ? tt('companion.oneAchievement') : tt('companion.achievementCount', { count }));
    }
}

// Now and then it takes a few steps along the bottom edge and comes back.
function scheduleWalk(): void {
    walkTimer = window.setTimeout(() => {
        if (canMove() && !away.value && !open.value && !dragging.value && !document.hidden) {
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
    window.clearTimeout(holdTimer);
    stopReaction();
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
    z-index: 1100; /* under the Vuetify dialogs */
    display: flex;
    flex-direction: column;
    gap: 8px;
    pointer-events: none;
    transition: transform 160ms ease;
}

/* over the Framework7 views, under its sheets and dialogs */
.finance-companion--mobile {
    z-index: 5500;
}

.finance-companion--below {
    flex-direction: column-reverse;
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

/* loose anywhere on the phone, so it fades out instead of dropping */
.finance-companion--mobile.finance-companion--away {
    transform: none;
    opacity: 0;
    transition: opacity 160ms ease, visibility 0s 160ms;
}

.finance-companion--mobile .finance-companion__pet {
    user-select: none;
    -webkit-user-select: none;
    -webkit-touch-callout: none;
}

.finance-companion--mobile .finance-companion__balloon {
    max-width: min(310px, calc(100vw - var(--companion-inset, 8px) - 8px));
}

.finance-companion__bit {
    position: absolute;
    left: calc(50% - 6px);
    font-size: 9px;
    font-weight: 800;
    pointer-events: none;
}

.finance-companion--mobile .finance-companion__pet {
    position: relative;
}

.finance-companion--dragging .finance-companion__pet {
    transition: none;
    scale: 1.15;
    cursor: grabbing;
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
    display: flex;
    align-items: center;
    gap: 10px;
    max-width: min(310px, calc(100vw - 16px));
    padding: 8px 6px 8px 14px;
    border: 1px solid #e4e2ea;
    border-radius: 16px;
    background: #fff;
    color: #1b1a2e;
    box-shadow: 0 8px 24px rgba(27, 26, 46, .18);
    font-size: 12.5px;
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
    flex: none;
    width: 28px;
    height: 28px;
    padding: 0;
    font-size: 18px;
    line-height: 1;
}

.finance-companion .finance-companion__keep {
    flex: none;
    min-height: 28px;
    padding: 0;
    color: #2f4cc0;
    font-size: inherit;
}

.dark .finance-companion .finance-companion__keep,
body:has(.v-theme--dark) .finance-companion .finance-companion__keep {
    color: #8fc7ff;
}

/* Room after the last row, so that it can be scrolled above the assistant. */
.has-companion .page > .page-content::after {
    content: '';
    display: block;
    height: 66px !important;
}

.has-companion .v-main {
    padding-bottom: 90px !important;
}

.has-companion .v-main::after {
    content: '';
    position: fixed;
    z-index: 900;
    bottom: 0;
    left: var(--v-layout-left);
    right: 0;
    height: 90px;
    background: rgb(var(--v-theme-background));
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
