<template>
    <div class="fiado-mark">
        <v-switch color="primary" density="compact" hide-details :label="tt('fiadoMark.switch')" :disabled="disabled" v-model="marked" />
        <v-text-field class="mt-2" autocomplete="off" maxlength="64" persistent-hint :label="tt('fiadoMark.person')"
                      :hint="tt('fiadoMark.hint')" :disabled="disabled" v-model="person" v-if="marked" />
    </div>
</template>

<script setup lang="ts">
import { useI18n } from '@/locales/helpers.ts';

defineProps<{
    disabled?: boolean;
}>();

const marked = defineModel<boolean>({ required: true });
const person = defineModel<string>('person', { required: true });

const { tt } = useI18n();
</script>
