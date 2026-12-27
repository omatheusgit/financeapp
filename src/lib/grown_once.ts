// A bar fills up once, when it arrives. After that the screen marks it as grown, so a bar that
// changes place or is drawn again does not fill from zero.
import { onBeforeUnmount, ref, watch, type Ref } from 'vue';

const GROW_DURATION: number = 600;

export function useGrownOnce(hasBars: () => boolean): Ref<boolean> {
    const grown = ref<boolean>(false);
    let timer: number = 0;

    watch(hasBars, value => {
        if (value && !timer) {
            timer = window.setTimeout(() => grown.value = true, GROW_DURATION);
        }
    }, { immediate: true });

    onBeforeUnmount(() => window.clearTimeout(timer));

    return grown;
}
