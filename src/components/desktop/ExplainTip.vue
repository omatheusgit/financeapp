<template>
    <v-menu location="bottom" :close-on-content-click="false" max-width="380">
        <template #activator="{ props: activator }">
            <v-btn v-bind="activator" class="explain-tip" variant="text" color="primary" :icon="true" size="44"
                   :aria-label="tt('format.misc.howItWorks', { subject: title })">
                <v-icon :icon="mdiInformationOutline" size="20" />
            </v-btn>
        </template>
        <v-card role="note" :title="title">
            <v-card-text class="explain-tip-text">{{ text }}</v-card-text>
        </v-card>
    </v-menu>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

import { mdiInformationOutline } from '@mdi/js';

// The "i" next to a number or block (issue #419). `title` and `text` arrive translated; line
// breaks in `text` are kept.
defineProps<{ title: string, text: string }>();

const { tt } = useI18n();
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
