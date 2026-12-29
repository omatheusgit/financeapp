<template>
    <f7-popup class="onboarding-popup" :close-by-backdrop-click="false" :close-on-escape="false"
              :opened="wizard.visible.value" @popup:closed="wizard.visible.value = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left>
                    <f7-link icon-f7="chevron_left" :aria-label="tt('Back')" v-if="wizard.canGoBack.value" @click="wizard.back"></f7-link>
                    <span class="onboarding-step-count">
                        {{ tt('onboarding.stepCount', { current: wizard.stepIndex.value + 1, total: wizard.steps.value.length }) }}
                    </span>
                </f7-nav-left>
                <f7-nav-right>
                    <f7-link :class="{ disabled: wizard.submitting.value }" :text="tt('Skip')" @click="wizard.skip"></f7-link>
                </f7-nav-right>
            </f7-navbar>

            <empty-state class="onboarding-art" :illustration="illustration" :title="stepTitle" :hint="stepHint" />

            <f7-block class="text-align-center margin-bottom-half finance-page-hint" v-if="wizard.isStepSaved.value">{{ tt('onboarding.alreadySaved') }}</f7-block>

            <div :inert="wizard.isStepSaved.value" :class="{ 'onboarding-locked': wizard.isStepSaved.value }">
                <f7-list strong inset dividers class="margin-top-half" v-if="wizard.currentStep.value === 'account'">
                    <f7-list-input type="text" :label="tt('onboarding.accountName')" maxlength="64"
                                   :placeholder="tt('onboarding.accountNamePlaceholder')"
                                   :value="wizard.accountName.value" @input="wizard.accountName.value = $event.target.value" />
                    <f7-list-input type="select" :label="tt('onboarding.accountType')"
                                   :value="wizard.accountCategory.value" @change="wizard.accountCategory.value = Number($event.target.value)">
                        <option :key="item.type" :value="item.type" v-for="item in accountTypes">{{ item.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" placeholder="0,00"
                                   :label="`${tt('onboarding.openingBalance')} (${wizard.defaultCurrency.value})`"
                                   :value="wizard.accountBalanceText.value" @input="wizard.accountBalanceText.value = $event.target.value" />
                </f7-list>

                <f7-list strong inset dividers class="margin-top-half" v-else-if="wizard.currentStep.value === 'categories'">
                    <f7-list-item checkbox :key="name" :title="name" :value="name"
                                  :checked="wizard.selectedCategoryNames.value.includes(name)"
                                  v-for="name in wizard.starterNames"
                                  @change="toggleCategory(name, $event.target.checked)" />
                </f7-list>

                <f7-list strong inset dividers class="margin-top-half" v-else>
                    <f7-list-input type="select" :label="tt('onboarding.limitCategory')"
                                   :value="wizard.limitCategoryId.value" @change="wizard.limitCategoryId.value = $event.target.value">
                        <option value="">-</option>
                        <option :key="category.id" :value="category.id" v-for="category in wizard.expenseCategories.value">{{ category.name }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" placeholder="0,00"
                                   :label="`${tt('onboarding.limitAmount')} (${wizard.defaultCurrency.value})`"
                                   :value="wizard.limitText.value" @input="wizard.limitText.value = $event.target.value" />
                    <f7-list-input type="text" maxlength="64" :label="tt('onboarding.goalName')"
                                   :placeholder="tt('onboarding.goalNamePlaceholder')"
                                   :value="wizard.goalName.value" @input="wizard.goalName.value = $event.target.value" />
                    <f7-list-input type="text" inputmode="decimal" placeholder="0,00"
                                   :label="`${tt('onboarding.goalTarget')} (${wizard.defaultCurrency.value})`"
                                   :value="wizard.goalTargetText.value" @input="wizard.goalTargetText.value = $event.target.value" />
                </f7-list>
            </div>

            <f7-block class="text-color-red text-align-center" v-if="errorText">{{ errorText }}</f7-block>

            <f7-block>
                <f7-button large fill :class="{ disabled: !wizard.canSubmit.value }" :loading="wizard.submitting.value"
                           :text="wizard.isLastStep.value ? tt('Finish') : tt('Continue')" @click="submit"></f7-button>
            </f7-block>
        </f7-page>
    </f7-popup>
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

function toggleCategory(name: string, checked: boolean): void {
    const names = wizard.selectedCategoryNames.value.filter(item => item !== name);
    wizard.selectedCategoryNames.value = checked ? [...names, name] : names;
}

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
.onboarding-popup .onboarding-locked {
    opacity: 0.6;
}

.onboarding-popup .onboarding-step-count {
    padding-inline: 16px;
    font-size: 13px;
    opacity: 0.7;
}
</style>
