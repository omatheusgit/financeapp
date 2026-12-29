<template>
    <v-dialog width="520" persistent scrollable v-model="wizard.visible.value">
        <v-card class="onboarding-dialog">
            <v-card-item class="pb-0">
                <div class="text-caption text-medium-emphasis">
                    {{ tt('onboarding.stepCount', { current: wizard.stepIndex.value + 1, total: wizard.steps.value.length }) }}
                </div>
                <v-card-title class="text-wrap px-0">{{ stepTitle }}</v-card-title>
                <v-progress-linear class="mt-2" color="primary" rounded :height="4"
                                   :model-value="((wizard.stepIndex.value + 1) / wizard.steps.value.length) * 100" />
            </v-card-item>

            <v-card-text class="pt-2">
                <empty-state class="onboarding-art" :illustration="illustration" :title="stepTitle" :hint="stepHint" />

                <v-alert class="mb-3" type="info" variant="tonal" density="compact" v-if="wizard.isStepSaved.value">
                    {{ tt('onboarding.alreadySaved') }}
                </v-alert>

                <div :inert="wizard.isStepSaved.value" :class="{ 'opacity-60': wizard.isStepSaved.value }">
                    <template v-if="wizard.currentStep.value === 'account'">
                        <v-text-field class="mb-3" density="comfortable" persistent-placeholder :label="tt('onboarding.accountName')"
                                      :placeholder="tt('onboarding.accountNamePlaceholder')" maxlength="64"
                                      v-model="wizard.accountName.value" />
                        <v-select class="mb-3" density="comfortable" :label="tt('onboarding.accountType')"
                                  item-title="title" item-value="type" :items="accountTypes"
                                  v-model="wizard.accountCategory.value" />
                        <v-text-field density="comfortable" persistent-placeholder inputmode="decimal" :label="tt('onboarding.openingBalance')"
                                      :prefix="wizard.defaultCurrency.value" placeholder="0,00"
                                      v-model="wizard.accountBalanceText.value" />
                    </template>

                    <template v-else-if="wizard.currentStep.value === 'categories'">
                        <v-chip-group column multiple selected-class="onboarding-chip-on" v-model="wizard.selectedCategoryNames.value">
                            <v-chip filter variant="outlined" :key="name" :value="name" v-for="name in wizard.starterNames">{{ name }}</v-chip>
                        </v-chip-group>
                    </template>

                    <template v-else>
                        <v-select class="mb-3" density="comfortable" :label="tt('onboarding.limitCategory')"
                                  item-title="name" item-value="id" :items="wizard.expenseCategories.value"
                                  v-model="wizard.limitCategoryId.value" />
                        <v-text-field class="mb-3" density="comfortable" persistent-placeholder inputmode="decimal" :label="tt('onboarding.limitAmount')"
                                      :prefix="wizard.defaultCurrency.value" placeholder="0,00"
                                      v-model="wizard.limitText.value" />
                        <v-text-field class="mb-3" density="comfortable" persistent-placeholder :label="tt('onboarding.goalName')"
                                      :placeholder="tt('onboarding.goalNamePlaceholder')" maxlength="64"
                                      v-model="wizard.goalName.value" />
                        <v-text-field density="comfortable" persistent-placeholder inputmode="decimal" :label="tt('onboarding.goalTarget')"
                                      :prefix="wizard.defaultCurrency.value" placeholder="0,00"
                                      v-model="wizard.goalTargetText.value" />
                    </template>
                </div>

                <v-alert class="mt-3" type="error" variant="tonal" density="compact" v-if="errorText">{{ errorText }}</v-alert>
            </v-card-text>

            <v-card-actions class="px-6 pb-4">
                <v-btn variant="text" :disabled="wizard.submitting.value" @click="wizard.skip">{{ tt('Skip') }}</v-btn>
                <v-spacer />
                <v-btn variant="text" v-if="wizard.canGoBack.value" @click="wizard.back">{{ tt('Back') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="wizard.submitting.value" :disabled="!wizard.canSubmit.value"
                       @click="submit">
                    {{ wizard.isLastStep.value ? tt('Finish') : tt('Continue') }}
                </v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import EmptyState from '@/components/common/EmptyState.vue';

import { computed, onMounted } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { categorizedArrayToPlainArray } from '@/lib/common.ts';
import { useOnboardingWizard, ONBOARDING_ACCOUNT_CATEGORIES } from '@/views/base/finance/OnboardingWizardBase.ts';

const { tt, getCurrentLanguageTag, getAllTransactionDefaultCategories } = useI18n();

const emit = defineEmits<{ (e: 'done'): void }>();


const wizard = useOnboardingWizard(() => emit('done'), () => categorizedArrayToPlainArray(getAllTransactionDefaultCategories(0, getCurrentLanguageTag())));
const errorText = wizard.errorText;

const accountTypes = computed(() => ONBOARDING_ACCOUNT_CATEGORIES.map(category => ({ type: category.type, title: tt(category.name) })));

const stepTitle = computed<string>(() => {
    switch (wizard.currentStep.value) {
        case 'account': return tt('onboarding.accountTitle');
        case 'categories': return tt('onboarding.categoriesTitle');
        default: return tt('onboarding.targetsTitle');
    }
});

const stepHint = computed<string>(() => {
    switch (wizard.currentStep.value) {
        case 'account': return tt('onboarding.accountHint');
        case 'categories': return tt('onboarding.categoriesHint');
        default: return tt('onboarding.targetsHint');
    }
});

const illustration = computed<'wallet' | 'target' | 'gauge'>(() => {
    switch (wizard.currentStep.value) {
        case 'account': return 'wallet';
        case 'categories': return 'gauge';
        default: return 'target';
    }
});

function submit(): void {
    errorText.value = '';
    wizard.submit().catch(() => {
        errorText.value = tt('onboarding.error');
    });
}

onMounted(() => {
    wizard.checkAndOpen();
});
</script>

<style>
.onboarding-dialog .ebk-empty-state {
    padding-block: 0 12px;
}

.onboarding-dialog .ebk-empty-state__title {
    display: none;
}
</style>
