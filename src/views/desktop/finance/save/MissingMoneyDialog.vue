<template>
    <!-- Saving more than the account has: two honest ways to get the money in the app first. -->
    <v-dialog width="520" :model-value="!!missing" @update:model-value="!$event && emit('close')">
        <v-card class="pa-2" v-if="missing">
            <template #title>{{ tt('save.missing.title') }}</template>
            <v-card-text>
                {{ tt('save.missing.text', { name: missing.accountName, amount: formatCents(missing.amount) }) }}
            </v-card-text>
            <v-card-actions class="flex-column align-stretch ga-2">
                <v-btn color="primary" variant="flat" @click="setBalance">{{ tt('save.missing.setBalance') }}</v-btn>
                <v-btn variant="tonal" @click="addEntry('income')">{{ tt('save.missing.income') }}</v-btn>
                <v-btn variant="tonal" @click="addEntry('transfer')" v-if="missing.sourceId">{{ tt('save.missing.transfer') }}</v-btn>
                <v-btn variant="text" @click="emit('close')">{{ tt('Cancel') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
    <current-balance-dialog ref="currentBalance" @saved="emit('saved')" />
    <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
</template>

<script setup lang="ts">
import { useTemplateRef } from 'vue';

import CurrentBalanceDialog from '@/views/desktop/finance/CurrentBalanceDialog.vue';
import EditDialog from '@/views/desktop/transactions/list/dialogs/EditDialog.vue';

import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';
import { type MissingMoney, missingEntry } from '@/views/base/finance/save/missingMoney.ts';
import { useDesktopSaveUi } from './ui.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

const props = defineProps<{ missing: MissingMoney | null }>();
const emit = defineEmits<{ close: [], saved: [] }>();

const { tt, formatCents } = useDesktopSaveUi();
const desktopPageStore = useDesktopPageStore();

const currentBalance = useTemplateRef<InstanceType<typeof CurrentBalanceDialog>>('currentBalance');
const editDialog = useTemplateRef<InstanceType<typeof EditDialog>>('editDialog');

function setBalance(): void {
    emit('close');
    currentBalance.value?.open();
}

function addEntry(kind: 'income' | 'transfer'): void {
    const missing = props.missing;

    if (!missing) {
        return;
    }

    emit('close');
    editDialog.value?.open({ ...missingEntry(missing, kind), noTransactionDraft: true }).then(result => {
        if (result && result.message) {
            desktopPageStore.addToast(result.message);
        }

        emit('saved');
    }).catch(error => {
        if (error) {
            desktopPageStore.addErrorToast(error);
        }
    });
}
</script>
