<template>
    <v-menu location="bottom" :close-on-content-click="false" max-width="380" v-model="opened">
        <template #activator="{ props: activator }">
            <v-btn v-bind="activator" class="explain-tip" variant="text" color="primary" :icon="true" size="44"
                   :aria-label="tt('format.misc.howItWorks', { subject: title })">
                <v-icon :icon="mdiInformationOutline" size="20" />
            </v-btn>
        </template>
        <v-card role="note" :title="title">
            <v-card-text class="explain-tip-text">{{ text }}</v-card-text>
            <v-card-actions v-if="!noTour">
                <v-btn variant="text" color="primary" @click="takeTour">{{ tt('tour.restartPage') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-menu>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTourStore } from '@/stores/tour.ts';

import { mdiInformationOutline } from '@mdi/js';

// The "i" next to a number or block (issue #419). `title` and `text` arrive translated; line
// breaks in `text` are kept. `noTour` drops the
// "explain this screen" button, for an "i" inside a form or detail that covers the screen.
defineProps<{ title: string, text: string, noTour?: boolean }>();

const { tt } = useI18n();
const tourStore = useTourStore();

const opened = ref<boolean>(false);

function takeTour(): void {
    opened.value = false;
    tourStore.start('page');
}
</script>

<style scoped>
/* the 44px touch area does not push the title or the row around */
.explain-tip {
    flex: none;
    margin: -12px -8px;
}

.explain-tip-text {
    white-space: pre-line;
    max-height: 60vh;
    overflow-y: auto;
}
</style>
