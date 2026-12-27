<template>
    <!-- the "i" of a block: opens on click, tap or keyboard, never on hover alone -->
    <button type="button" class="explain-tip" :aria-label="label" @click.stop>
        <v-icon :icon="mdiInformationOutline" size="18" />
        <v-menu activator="parent" location="bottom" :close-on-content-click="false">
            <v-card class="explain-tip__card" max-width="320" role="note">
                <v-card-text>
                    <div class="font-weight-bold mb-1">{{ tt(topic) }}</div>
                    <div>{{ tt(text) }}</div>
                </v-card-text>
            </v-card>
        </v-menu>
    </button>
</template>

<script setup lang="ts">
import { computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { mdiInformationOutline } from '@mdi/js';

// topic and text are locale keys.
const props = defineProps<{
    topic: string;
    text: string;
}>();

const { tt } = useI18n();

const label = computed<string>(() => tt('explain.label', { topic: tt(props.topic) }));
</script>

<style scoped>
/* a 44px touch area that does not push the title or the row around */
.explain-tip {
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    margin: -12px -8px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: rgb(var(--v-theme-primary));
    vertical-align: middle;
    cursor: pointer;
}
</style>
