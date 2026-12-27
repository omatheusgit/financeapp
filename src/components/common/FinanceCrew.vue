<template>
    <div class="finance-crew">
        <finance-assistant class="finance-crew__member" :key="character" :character="character" :size="size"
                           :mood="moods?.[character] ?? 'normal'" :loading="loading"
                           v-for="character in ASSISTANT_CHARACTERS" />
    </div>
</template>

<script setup lang="ts">
import FinanceAssistant from './FinanceAssistant.vue';

import { ASSISTANT_CHARACTERS, type AssistantCharacter, type AssistantMood } from '@/lib/assistant_art.ts';

withDefaults(defineProps<{
    size?: number; // of each one
    moods?: Partial<Record<AssistantCharacter, AssistantMood>>;
    loading?: boolean;
}>(), {
    size: 48
});
</script>

<style scoped>
.finance-crew {
    display: flex;
    justify-content: center;
    align-items: flex-end;
    gap: 4px;
}
</style>
