<template>
    <f7-page @page:afterin="onPageAfterIn">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('currentBalance.title')"></f7-nav-title>
            <f7-nav-right>
                <screen-help path="/finance/current-balance" />
            </f7-nav-right>
        </f7-navbar>

        <f7-block>{{ tt('currentBalance.hint') }}</f7-block>

        <f7-block class="text-align-center" v-if="loading"><f7-preloader /></f7-block>
        <f7-block strong inset v-else-if="!rows.length">{{ tt('currentBalance.empty') }}</f7-block>

        <f7-list strong inset dividers v-else>
            <f7-list-input type="text" inputmode="decimal" placeholder="0,00" autocomplete="off"
                           :key="row.accountId" v-for="row in rows"
                           :label="row.name" :value="row.text" :disabled="saving"
                           :info="tt('currentBalance.inApp', { amount: formatBalance(row) })"
                           :error-message="tt('currentBalance.invalid')" :error-message-force="isInvalid(row)"
                           @input="row.text = $event.target.value" />
        </f7-list>

        <f7-block v-if="rows.length">
            <f7-button fill large :class="{ 'disabled': !changed || invalid || saving }" @click="submit">{{ tt('Save') }}</f7-button>
        </f7-block>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useCurrentBalanceBase } from '@/views/base/finance/CurrentBalanceBase.ts';

import type { Router } from 'framework7/types';

const props = defineProps<{
    f7router: Router.Router;
}>();

const { tt } = useI18n();
const { showToast } = useI18nUIComponents();
const { rows, loading, saving, invalid, changed, isInvalid, formatBalance, load, save } = useCurrentBalanceBase();

function onPageAfterIn(): void {
    if (saving.value || changed.value) {
        return;
    }

    load().catch(error => {
        if (!error.processed) {
            showToast('currentBalance.loadFailed');
        }
    });
}

function submit(): void {
    if (!changed.value || invalid.value || saving.value) {
        return;
    }

    save().then(() => {
        showToast('currentBalance.saved');
        props.f7router.back();
    }).catch(error => {
        if (!error.processed) {
            showToast('currentBalance.saveFailed');
        }
    });
}
</script>
