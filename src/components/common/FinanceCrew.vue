<template>
    <div class="finance-crew">
        <button type="button" class="finance-crew__member" :key="member.name" :class="{ 'finance-crew__member-poked': poked === member.name }"
                :style="{ animationDelay: `${index * 0.3}s` }" :aria-label="tt('Your financial assistants')"
                @click.stop="poked = member.name" @animationend="onAnimationEnd($event, member.name)"
                v-for="(member, index) in members">
            <img class="finance-crew__image" alt="" width="100" height="100" :src="`${MASCOT_IMAGE_PATH}/${member.image}.svg`" />
        </button>
    </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { MASCOT_IMAGE_PATH } from '@/consts/asset.ts';

const { tt } = useI18n();

const insightsStore = useFinanceInsightsStore();

const poked = ref<string>('');
const members = computed(() => [
    { name: 'note', image: 'note' },
    { name: 'piggy', image: 'piggy' },
    { name: 'coin', image: 'coin' },
    // the card looks worried while something needs attention
    { name: 'card', image: insightsStore.daily?.mood === 'worried' ? 'card-worried' : 'card' },
    { name: 'box', image: 'box' }
]);

function onAnimationEnd(event: AnimationEvent, name: string): void {
    if (event.animationName.startsWith('finance-crew-poke') && poked.value === name) {
        poked.value = '';
    }
}
</script>

<style scoped>
.finance-crew {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    gap: 6px;
}

.finance-crew__member {
    width: 52px;
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
    animation: finance-crew-bob 2.6s ease-in-out infinite;
}

.finance-crew__image {
    display: block;
    width: 100%;
    height: auto;
}

.finance-crew__member-poked {
    animation: finance-crew-poke 700ms ease;
}

@keyframes finance-crew-bob {
    0%, 100% {
        transform: translateY(0) rotate(-4deg);
    }

    50% {
        transform: translateY(-6px) rotate(4deg);
    }
}

@keyframes finance-crew-poke {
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
</style>
