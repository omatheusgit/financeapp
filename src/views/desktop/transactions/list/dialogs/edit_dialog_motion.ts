// Movement of the entry dialog (docs/design/ux-vida.md, "Anotar gasto"). It only changes opacity and
// position, and nothing waits for it: fields take focus and typing while they move.
import { type ComponentPublicInstance, type Ref, onScopeDispose, ref, watch } from 'vue';

// The dialog rises in 240ms and the last block starts 120ms later.
const ARRIVAL_MS = 400;

interface EntryMotionSources {
    form: Readonly<Ref<ComponentPublicInstance | null>>;
    window: Readonly<Ref<ComponentPublicInstance | null>>;
    tabs: string[]; // top to bottom, as they are listed
    activeTab: Ref<string>;
    type: () => number;
    ready: () => boolean;
}

function animate(element: Element | undefined, from: Keyframe, duration: number): void {
    if (!element || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    element.animate([from, { opacity: 1, transform: 'none' }], { duration, easing: 'cubic-bezier(0.2, 0.8, 0.2, 1)' });
}

export function useEntryMotion(sources: EntryMotionSources) {
    const arriving = ref<boolean>(false);
    let timer: number | undefined;

    // Call when the dialog opens. Blocks that show up after the arrival do not rise.
    function arrive(): void {
        arriving.value = true;
        window.clearTimeout(timer);
        timer = window.setTimeout(() => arriving.value = false, ARRIVAL_MS);
    }

    // Another type swaps some fields: a short fade, without sequence and without the amount.
    watch(sources.type, () => {
        if (!sources.ready() || arriving.value) {
            return;
        }

        sources.form.value?.$el.querySelectorAll(':scope > .v-row > .v-col:not(.transaction-edit-still)')
            .forEach((block: Element) => animate(block, { opacity: 0.2 }, 160));
    }, { flush: 'post' });

    // Another tab slides in from the side it is listed on.
    watch(sources.activeTab, (tab, previous) => {
        if (!sources.ready()) {
            return;
        }

        const offset = sources.tabs.indexOf(tab) > sources.tabs.indexOf(previous) ? 26 : -26;
        animate(sources.window.value?.$el, { opacity: 0, transform: `translateY(${offset}px)` }, 220);
    }, { flush: 'post' });

    onScopeDispose(() => window.clearTimeout(timer));

    return { arriving, arrive };
}
