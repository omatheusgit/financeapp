// Pointer-event swipe for a card (touch, pen and mouse). The decision rule is in review_queue.ts; this only tracks
// the drag. A vertical drag is left to the browser so the page can still scroll.

import { ref, computed } from 'vue';

import { type SwipeDecision, getSwipeDecision } from '@/lib/review_queue.ts';

/** Movement before the gesture is read as horizontal or vertical. */
const GESTURE_LOCK_DISTANCE = 8;

export interface SwipeCardOptions {
    /** Start a drag even on buttons and links (a list of tappable rows used as a swipe area). */
    readonly allowOnInteractive?: boolean;
}

export function useSwipeCard(onSwipe: (decision: Exclude<SwipeDecision, null>) => void, options: SwipeCardOptions = {}) {
    const deltaX = ref<number>(0);
    const dragging = ref<boolean>(false);

    let startX = 0;
    let startY = 0;
    let pointerId: number | null = null;
    let locked: 'horizontal' | 'vertical' | null = null;
    let cardWidth = 0;
    let captured = false;

    /** What a release at the current position would do, for the visual hint. */
    const pendingDecision = computed<SwipeDecision>(() => getSwipeDecision(deltaX.value, cardWidth || 300));

    function onPointerDown(event: PointerEvent): void {
        if (pointerId !== null || (event.pointerType === 'mouse' && event.button !== 0)) {
            return;
        }

        // buttons inside the card keep working: a press on them never starts a drag
        if (!options.allowOnInteractive && (event.target as HTMLElement | null)?.closest('button, a, input')) {
            return;
        }

        pointerId = event.pointerId;
        startX = event.clientX;
        startY = event.clientY;
        locked = null;
        captured = false;
        cardWidth = (event.currentTarget as HTMLElement).getBoundingClientRect().width;
        dragging.value = true;
    }

    function onPointerMove(event: PointerEvent): void {
        if (event.pointerId !== pointerId) {
            return;
        }

        const dx = event.clientX - startX;
        const dy = event.clientY - startY;

        if (!locked && Math.max(Math.abs(dx), Math.abs(dy)) >= GESTURE_LOCK_DISTANCE) {
            locked = Math.abs(dx) >= Math.abs(dy) ? 'horizontal' : 'vertical';
        }

        if (locked === 'horizontal') {
            // captured only once the drag is clearly horizontal, so a plain tap still reaches the element under it
            if (!captured) {
                captured = true;
                (event.currentTarget as HTMLElement).setPointerCapture?.(event.pointerId);
            }

            deltaX.value = dx;
        }
    }

    function finish(event: PointerEvent, cancelled: boolean): void {
        if (event.pointerId !== pointerId) {
            return;
        }

        const decision = cancelled ? null : getSwipeDecision(deltaX.value, cardWidth);
        pointerId = null;
        locked = null;
        dragging.value = false;
        deltaX.value = 0;

        if (decision) {
            onSwipe(decision);
        }
    }

    return {
        deltaX,
        dragging,
        pendingDecision,
        handlers: {
            onPointerdown: onPointerDown,
            onPointermove: onPointerMove,
            onPointerup: (event: PointerEvent) => finish(event, false),
            onPointercancel: (event: PointerEvent) => finish(event, true)
        }
    };
}
