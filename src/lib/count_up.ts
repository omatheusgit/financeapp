import { onBeforeUnmount, ref, watch, type Ref } from 'vue';

const COUNT_UP_DURATION = 700;

export function getCountUpValue(from: number, to: number, elapsed: number, duration: number = COUNT_UP_DURATION): number {
    if (elapsed >= duration) {
        return to;
    }

    const progress = Math.max(0, elapsed) / duration;
    const eased = 1 - Math.pow(1 - progress, 3);

    return Math.round(from + (to - from) * eased);
}

// Counts from the last value shown to the new one. The first value appears at once,
// so an amount of money is never shown as something it has not been.
export function useCountUp(source: () => number | null, getLast: () => number | null, setLast: (value: number) => void): Ref<number> {
    const shown = ref<number>(getLast() ?? source() ?? 0);
    let frame = 0;

    watch(source, target => {
        if (target === null) {
            return;
        }

        cancelAnimationFrame(frame);
        const from = getLast();
        setLast(target);

        if (from === null || from === target || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            shown.value = target;
            return;
        }

        const start = performance.now();
        const step = (now: number) => {
            shown.value = getCountUpValue(from, target, now - start);

            if (now - start < COUNT_UP_DURATION) {
                frame = requestAnimationFrame(step);
            }
        };

        shown.value = from;
        frame = requestAnimationFrame(step);
    }, { immediate: true });

    onBeforeUnmount(() => cancelAnimationFrame(frame));

    return shown;
}
