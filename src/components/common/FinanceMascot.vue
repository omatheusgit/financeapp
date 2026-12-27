<template>
    <button type="button" class="finance-mascot" :class="{ 'finance-mascot-poked': poked }" :aria-label="tt('Your financial consultant')"
            @click.stop="poked = true" @animationend="poked = false">
        <img class="finance-mascot__image" alt="" width="200" height="220" :src="image" />
    </button>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useFinanceInsightsStore } from '@/stores/financeInsights.ts';

import { getMascotImage } from '@/lib/finance/insights.ts';

const { tt } = useI18n();

const insightsStore = useFinanceInsightsStore();

const poked = ref<boolean>(false);
const image = computed<string>(() => getMascotImage(insightsStore.daily?.mood));
</script>

<style scoped>
.finance-mascot {
    width: 68px;
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
}

.finance-mascot__image {
    display: block;
    width: 100%;
    height: auto;
}

.finance-mascot-poked {
    animation: finance-mascot-poke 500ms ease-out;
}

@keyframes finance-mascot-poke {
    35% {
        transform: translateY(-8px) rotate(-4deg);
    }
}
</style>
