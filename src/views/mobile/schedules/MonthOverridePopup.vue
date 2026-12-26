<template>
    <f7-popup push swipe-to-close :opened="show" @popup:closed="show = false">
        <f7-page>
            <f7-navbar>
                <f7-nav-left><f7-link popup-close :text="tt('Close')"></f7-link></f7-nav-left>
                <f7-nav-title :title="template?.name ?? ''"></f7-nav-title>
                <f7-nav-right>
                    <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                </f7-nav-right>
            </f7-navbar>
            <f7-block class="margin-vertical-half text-color-gray">{{ tt('scheduleMonthOverrideHint') }}</f7-block>
            <f7-list strong inset dividers>
                <f7-list-item radio :title="tt('Skip this month')" :checked="action === 'skip'" @change="action = 'skip'"></f7-list-item>
                <f7-list-item radio :title="tt('Change the amount')" :checked="action === 'amount'" @change="action = 'amount'"></f7-list-item>
                <f7-list-input type="month" :label="tt('Month')" :min="minMonth" :value="month" @input="month = $event.target.value" />
                <f7-list-input type="text" inputmode="decimal" :label="tt('Amount for this month')" v-if="action === 'amount'"
                               :value="amountText" @input="amountText = $event.target.value" />
            </f7-list>
            <f7-block-title>{{ tt('Upcoming changed months') }}</f7-block-title>
            <f7-block class="text-color-gray" v-if="!templateOverrides.length">{{ tt('No changed months') }}</f7-block>
            <f7-list strong inset dividers v-else>
                <f7-list-item swipeout :key="item.id" v-for="item in templateOverrides"
                              :title="formatMonth(item.year, item.month)"
                              :footer="item.action === 'skip' ? tt('Month skipped') : tt('format.misc.monthAmountChangedTo', { amount: formatCents(item.amount, currency) })">
                    <f7-swipeout-actions right>
                        <f7-swipeout-button color="red" close :text="tt('Remove')" @click="remove(item)"></f7-swipeout-button>
                    </f7-swipeout-actions>
                </f7-list-item>
            </f7-list>
        </f7-page>
    </f7-popup>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useMobileFinancePage } from '@/views/mobile/finance/financePageHelpers.ts';

import { useAccountsStore } from '@/stores/account.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { TransactionTemplate } from '@/models/transaction_template.ts';
import type { ScheduleOverrideAction, ScheduleOverrideResponse } from '@/models/finance_schedule.ts';

import services from '@/lib/services.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { getYearMonthDayDateTime } from '@/lib/datetime.ts';

const { formatDateTimeToGregorianLikeLongYearMonth } = useI18n();
const { tt, showToast, formatCents, handleError } = useMobileFinancePage();
const accountsStore = useAccountsStore();

const show = ref<boolean>(false);
const submitting = ref<boolean>(false);
const template = ref<TransactionTemplate | null>(null);
const action = ref<ScheduleOverrideAction>('skip');
const month = ref<string>('');
const amountText = ref<string>('');
const overrides = ref<ScheduleOverrideResponse[]>([]);

const currency = computed<string>(() => template.value ? (accountsStore.allAccountsMap[template.value.sourceAccountId]?.currency ?? '') : '');
const minMonth = computed<string>(() => toMonthText(new Date()));
const templateOverrides = computed<ScheduleOverrideResponse[]>(() => overrides.value.filter(item => item.templateId === template.value?.id));
const amount = computed<number | null>(() => parseAmountTextToCents(amountText.value));
const canSubmit = computed<boolean>(() => {
    if (!template.value || !/^\d{4}-\d{2}$/.test(month.value) || month.value < minMonth.value) {
        return false;
    }

    return action.value === 'skip' || (amount.value !== null && amount.value > 0 && amount.value <= TRANSACTION_MAX_AMOUNT);
});

function toMonthText(date: Date): string {
    return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}`;
}

function formatMonth(year: number, m: number): string {
    return formatDateTimeToGregorianLikeLongYearMonth(getYearMonthDayDateTime(year, m, 1));
}

function loadOverrides(): void {
    const now = new Date();

    services.getScheduleOverrides({ fromYear: now.getFullYear(), fromMonth: now.getMonth() + 1 }).then(response => {
        overrides.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve changed months');
    });
}

function open(target: TransactionTemplate): void {
    const now = new Date();
    template.value = target;
    action.value = 'skip';
    month.value = toMonthText(new Date(now.getFullYear(), now.getMonth() + 1, 1));
    amountText.value = (target.sourceAmount / 100).toFixed(2).replace('.', ',');
    overrides.value = [];
    show.value = true;
    loadOverrides();
}

function submit(): void {
    if (!canSubmit.value || !template.value) {
        return;
    }

    submitting.value = true;

    services.addScheduleOverride({
        templateId: template.value.id,
        year: Number(month.value.slice(0, 4)),
        month: Number(month.value.slice(5)),
        action: action.value,
        amount: action.value === 'amount' ? amount.value as number : 0
    }).then(() => {
        showToast('Month change saved');
        loadOverrides();
    }).catch(error => {
        handleError(error, 'Unable to save month change');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(item: ScheduleOverrideResponse): void {
    services.deleteScheduleOverride({ id: item.id }).then(() => {
        showToast('Month change removed');
        loadOverrides();
    }).catch(error => {
        handleError(error, 'Unable to remove month change');
    });
}

defineExpose({
    open
});
</script>
