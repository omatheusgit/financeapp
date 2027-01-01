<template>
    <v-dialog width="480" v-model="opened">
        <v-card class="pa-2 dividend-delete" v-if="dividend">
            <template #title>{{ tt('investments.dividends.deleteTitle') }}</template>
            <v-card-text>
                <div>{{ question }}</div>
                <div class="mt-3">{{ consequence }}</div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="opened = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="error" variant="flat" :loading="submitting" :disabled="submitting" @click="submit">{{ tt('Delete') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { useDividendRemove } from '@/views/base/finance/investments/dividends.ts';
import { useDesktopSaveUi } from '../save/ui.ts';

const emit = defineEmits<{ changed: [] }>();

const ui = useDesktopSaveUi();
const { tt } = ui;

const { opened, submitting, dividend, question, consequence, open, submit } = useDividendRemove(ui, emit);

defineExpose({ open });
</script>
