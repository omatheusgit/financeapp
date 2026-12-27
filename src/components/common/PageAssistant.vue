<template>
    <div class="page-assistant">
        <button type="button" class="page-assistant__character" :class="{ 'page-assistant__character-poked': poked }"
                :aria-label="tt('Your financial assistants')"
                @click="poked = true" @animationend="onAnimationEnd">
            <img class="page-assistant__image" alt="" width="100" height="100" :src="`${MASCOT_IMAGE_PATH}/${character}.svg`" />
        </button>
        <div class="page-assistant__bubble">{{ tt(message) }}</div>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { MASCOT_IMAGE_PATH } from '@/consts/asset.ts';

defineProps<{
    character: 'coin' | 'piggy' | 'card' | 'box' | 'note';
    message: string;
}>();

const { tt } = useI18n();

const poked = ref<boolean>(false);

function onAnimationEnd(event: AnimationEvent): void {
    if (event.animationName.startsWith('page-assistant-poke')) {
        poked.value = false;
    }
}
</script>

<style scoped>
.page-assistant {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-block-end: 16px;
}

.page-assistant__character {
    flex: none;
    width: 68px;
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
    animation: page-assistant-bob 2.6s ease-in-out infinite;
}

.page-assistant__image {
    display: block;
    width: 100%;
    height: auto;
    filter: drop-shadow(0 3px 6px rgba(20, 27, 61, 0.25));
}

.page-assistant__character-poked {
    animation: page-assistant-poke 700ms ease;
}

.page-assistant__bubble {
    padding: 10px 14px;
    border-radius: 18px 18px 18px 4px;
    background: #2f4cc0;
    color: #ffffff;
    font-weight: 600;
    animation: page-assistant-say 500ms cubic-bezier(0.34, 1.56, 0.64, 1) 200ms backwards;
}

@keyframes page-assistant-bob {
    0%, 100% {
        transform: translateY(0) rotate(-4deg);
    }

    50% {
        transform: translateY(-6px) rotate(4deg);
    }
}

@keyframes page-assistant-poke {
    20% {
        transform: scale(1.25, 0.8);
    }

    45% {
        transform: scale(0.85, 1.2) translateY(-14px);
    }

    70% {
        transform: rotate(14deg);
    }
}

@keyframes page-assistant-say {
    from {
        opacity: 0;
        transform: scale(0.6);
    }
}
</style>
