<template>
    <span class="fa-pet" aria-hidden="true" :class="[CHARACTER_CLASSES[character], stateClass, { 'sem-movimento': still }]"
          :style="{ width: `${size}px`, height: `${size}px` }" @animationend="onAnimationEnd">
        <svg :viewBox="ASSISTANT_VIEW_BOX" :width="size" :height="size" v-html="ASSISTANT_ART[character][mood]"></svg>
    </span>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

import { ASSISTANT_ART, ASSISTANT_VIEW_BOX, type AssistantCharacter, type AssistantMood } from '@/lib/assistant_art.ts';
import { isEnableAnimate } from '@/lib/settings.ts';

import './assistant_motion.css';

// Decoration only, so screen readers skip it: whoever places it gives the name, the text and the
// tap action. poke() plays the touch reaction.

// class names used by assistant_motion.css
const CHARACTER_CLASSES: Record<AssistantCharacter, string> = {
    coin: 'moeda',
    piggy: 'porquinho',
    card: 'cartao',
    box: 'caixinha',
    note: 'nota',
    sprout: 'broto'
};

const MOOD_CLASSES: Record<AssistantMood, string> = {
    normal: 'parado',
    attention: 'atencao',
    celebrating: 'comemorando',
    empty: 'vazio'
};

const props = withDefaults(defineProps<{
    character: AssistantCharacter;
    mood?: AssistantMood;
    size?: number;
    loading?: boolean;
}>(), {
    mood: 'normal',
    size: 56
});

const still = !isEnableAnimate();
const poked = ref<boolean>(false);
const stateClass = computed<string>(() => {
    if (poked.value) {
        return 'toque';
    }

    return props.loading ? 'carregando' : MOOD_CLASSES[props.mood];
});

function poke(): void {
    poked.value = !still && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function onAnimationEnd(event: AnimationEvent): void {
    if (event.animationName === `${CHARACTER_CLASSES[props.character]}-toque`) {
        poked.value = false;
    }
}

defineExpose({ poke });
</script>
