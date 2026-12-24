<template>
    <v-dialog width="560" scrollable :persistent="saving || changed" v-model="showState">
        <v-card class="pa-2">
            <v-card-title>{{ tt('currentBalance.title') }}</v-card-title>
            <v-card-text>
                <p class="text-medium-emphasis mb-4">{{ tt('currentBalance.hint') }}</p>
                <v-progress-linear indeterminate v-if="loading" />
                <p v-else-if="!rows.length">{{ tt('currentBalance.empty') }}</p>
                <div class="d-flex align-center flex-wrap ga-3 mb-3" :key="row.accountId" v-for="row in rows">
                    <div class="current-balance-name flex-grow-1">
                        <div class="text-truncate">{{ row.name }}</div>
                        <small class="text-medium-emphasis">{{ tt('currentBalance.inApp', { amount: formatBalance(row) }) }}</small>
                    </div>
                    <v-text-field class="current-balance-field flex-grow-0" density="comfortable" inputmode="decimal"
                                  autocomplete="off" placeholder="0,00" persistent-placeholder
                                  :label="tt('currentBalance.today')"
                                  :disabled="saving" :hide-details="!isInvalid(row)"
                                  :error-messages="isInvalid(row) ? [tt('currentBalance.invalid')] : []"
                                  v-model="row.text" @keydown.enter="submit" />
                </div>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn color="secondary" variant="text" :disabled="saving" @click="showState = false">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" variant="tonal" :loading="saving" :disabled="!changed || invalid" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useCurrentBalanceBase } from '@/views/base/finance/CurrentBalanceBase.ts';

import { useDesktopPageStore } from '@/stores/desktopPage.ts';

const emit = defineEmits<{ (e: 'saved'): void }>();

const { tt } = useI18n();
const { rows, loading, saving, invalid, changed, isInvalid, formatBalance, load, save } = useCurrentBalanceBase();
const desktopPageStore = useDesktopPageStore();

const showState = ref<boolean>(false);

function open(): void {
    showState.value = true;

    load().catch(error => {
        if (!error.processed) {
            desktopPageStore.addErrorToast('currentBalance.loadFailed');
        }
    });
}

function submit(): void {
    if (!changed.value || invalid.value || saving.value) {
        return;
    }

    save().then(() => {
        showState.value = false;
        desktopPageStore.addToast('currentBalance.saved');
        emit('saved');
    }).catch(error => {
        if (!error.processed) {
            desktopPageStore.addErrorToast('currentBalance.saveFailed');
        }

        emit('saved');
    });
}

defineExpose({
    open
});
</script>

<style scoped>
.current-balance-name {
    min-width: 160px;
    flex-basis: 0;
}

.current-balance-field {
    width: 200px;
}
</style>
