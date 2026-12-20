import { describe, expect, it, vi } from 'vitest';

import { useSwipeCard } from '@/lib/swipe_card.ts';

function pointer(type: string, x: number, y: number, extra: Record<string, unknown> = {}) {
    const element = { closest: () => null, getBoundingClientRect: () => ({ width: 300 }), setPointerCapture: vi.fn() };
    return { type, pointerId: 1, pointerType: 'touch', button: 0, clientX: x, clientY: y, target: element, currentTarget: element, ...extra } as unknown as PointerEvent;
}

describe('useSwipeCard', () => {
    it('does not stay stuck when a press turns vertical and is released outside', () => {
        const onSwipe = vi.fn();
        const { handlers, dragging } = useSwipeCard(onSwipe);

        handlers.onPointerdown(pointer('pointerdown', 100, 100));
        handlers.onPointermove(pointer('pointermove', 102, 140));
        expect(dragging.value).toBe(false);

        // a later swipe works although the vertical press never got a pointerup
        handlers.onPointerdown(pointer('pointerdown', 10, 100));
        handlers.onPointermove(pointer('pointermove', 200, 100));
        handlers.onPointerup(pointer('pointerup', 200, 100));
        expect(onSwipe).toHaveBeenCalledTimes(1);
    });

    it('resets an uncaptured press released outside through the window listener', () => {
        const added: Record<string, (event: PointerEvent) => void> = {};
        vi.stubGlobal('window', {
            addEventListener: (name: string, fn: (event: PointerEvent) => void) => { added[name] = fn; },
            removeEventListener: (name: string) => { delete added[name]; }
        });

        try {
            const onSwipe = vi.fn();
            const { handlers, dragging } = useSwipeCard(onSwipe);

            handlers.onPointerdown(pointer('pointerdown', 100, 100));
            handlers.onPointermove(pointer('pointermove', 103, 101));
            expect(dragging.value).toBe(true);

            added['pointerup']?.(pointer('pointerup', 400, 400));
            expect(dragging.value).toBe(false);
            expect(added['pointerup']).toBeUndefined();
            expect(onSwipe).not.toHaveBeenCalled();
        } finally {
            vi.unstubAllGlobals();
        }
    });
});
