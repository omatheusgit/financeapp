<template>
    <main-page-layout no-navbar>
        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <template #title>
                            <div class="title-and-toolbar d-flex align-center">
                                <v-icon :icon="mdiCardsOutline" class="me-2" />
                                <span>{{ tt('Review') }}</span>
                                <v-btn density="compact" color="default" variant="text" class="ms-2"
                                       :aria-label="tt('Refresh')" :icon="true" :loading="loading" @click="reload">
                                    <template #loader>
                                        <v-progress-circular indeterminate size="20"/>
                                    </template>
                                    <v-icon :icon="mdiRefresh" size="24" />
                                    <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
                                </v-btn>
                            </div>
                        </template>

                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('reviewPageHint') }}</div>

                            <v-progress-linear indeterminate v-if="loading" />
                            <p class="text-body-medium text-error" v-else-if="failed">{{ tt('Could not load the entries to review.') }}</p>

                            <ReviewCardStack v-else-if="current" :item="current" :category="getCategory(current)" :account="getAccount(current)" :upcoming-count="upcoming.length"
                                             :amount="formatAmount(current)" :amount-color="getAmountColor(current)"
                                             :description="getDescription(current)" :date="formatDate(current)"
                                             :progress-text="progressText" :can-undo="canUndo"
                                             @confirm="confirm" @edit="edit" @undo="undo" />

                            <template v-else>
                                <EmptyState illustration="receipt" :title="totalCount ? tt('All reviewed') : tt('Nothing to review')"
                                            :hint="tt('emptyStateReviewHint')">
                                    <v-btn variant="text" color="primary" :prepend-icon="mdiUndo" v-if="canUndo" @click="undo">{{ tt('Undo') }}</v-btn>
                                </EmptyState>
                            </template>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>
        </template>
    </main-page-layout>

    <edit-dialog ref="editDialog" :type="TransactionEditPageType.Transaction" />
    <snack-bar ref="snackbar" />
</template>

<script setup lang="ts">
import MainPageLayout from '@/components/desktop/MainPageLayout.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import ReviewCardStack from '@/components/common/ReviewCardStack.vue';
import SnackBar from '@/components/desktop/SnackBar.vue';
import EditDialog from '@/views/desktop/transactions/list/dialogs/EditDialog.vue';

import { computed, useTemplateRef } from 'vue';
import { useTheme } from 'vuetify';

import { useI18n } from '@/locales/helpers.ts';
import { useReviewPageBase } from '@/views/base/finance/ReviewPageBase.ts';
import { TransactionEditPageType } from '@/views/base/transactions/TransactionEditPageBase.ts';

import { ThemeType } from '@/core/theme.ts';

import { mdiCardsOutline, mdiRefresh, mdiUndo } from '@mdi/js';

type SnackBarType = InstanceType<typeof SnackBar>;
type EditDialogType = InstanceType<typeof EditDialog>;

const theme = useTheme();

const { tt } = useI18n();
const {
    loading,
    failed,
    current,
    upcoming,
    canUndo,
    totalCount,
    reviewedCount,
    load,
    confirm,
    undo,
    getCategory,
    getAccount,
    getDescription,
    formatAmount,
    getAmountColor,
    formatDate
} = useReviewPageBase(() => theme.global.name.value === ThemeType.Dark);

const snackbar = useTemplateRef<SnackBarType>('snackbar');
const editDialog = useTemplateRef<EditDialogType>('editDialog');

const progressText = computed<string>(() => tt('format.misc.reviewProgress', { done: reviewedCount.value, total: totalCount.value }));

function edit(): void {
    const item = current.value;

    if (!item) {
        return;
    }

    editDialog.value?.open({ id: item.id, type: item.type }).then(result => {
        if (result && result.message) {
            snackbar.value?.showMessage(result.message);
        }

        reload();
    }).catch(error => {
        if (error) {
            snackbar.value?.showError(error);
        }
    });
}

function reload(): void {
    load().catch(error => {
        if (!error.processed) {
            snackbar.value?.showError(error);
        }
    });
}

reload();
</script>
