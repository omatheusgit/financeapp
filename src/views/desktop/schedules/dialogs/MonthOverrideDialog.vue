<template>
    <v-dialog width="560" v-model="show">
        <v-card class="pa-2">
            <template #title>{{ template?.name }}</template>
            <template #subtitle>{{ tt('scheduleMonthOverrideHint') }}</template>
            <v-card-text>
                <v-row>
                    <v-col cols="12">
                        <v-btn-toggle class="toggle-buttons" density="compact" color="primary" variant="outlined"
                                      mandatory="force" :disabled="submitting" v-model="action">
                            <v-btn value="skip" :prepend-icon="mdiCalendarRemoveOutline">{{ tt('Skip this month') }}</v-btn>
                            <v-btn value="amount" :prepend-icon="mdiCashEdit">{{ tt('Change the amount') }}</v-btn>
                        </v-btn-toggle>
                    </v-col>
                    <v-col cols="12" sm="6">
                        <v-text-field :label="tt('Month')" type="month" :min="minMonth"
                                      :disabled="submitting" v-model="month" />
                    </v-col>
                    <v-col cols="12" sm="6" v-if="action === 'amount'">
                        <amount-input :label="tt('Amount for this month')" :currency="currency" :show-currency="true"
                                      :persistent-placeholder="true" :disabled="submitting" v-model="amount" />
                    </v-col>
                </v-row>

                <div class="text-subtitle-1 mt-2 mb-1">{{ tt('Upcoming changed months') }}</div>
                <div class="text-medium-emphasis" v-if="!loading && !templateOverrides.length">{{ tt('No changed months') }}</div>
                <v-skeleton-loader type="text" :loading="true" v-if="loading" />
                <v-list density="compact" class="py-0" v-if="!loading && templateOverrides.length">
                    <v-list-item class="px-0" :key="item.id" v-for="item in templateOverrides">
                        <template #prepend>
                            <v-icon :icon="item.action === 'skip' ? mdiCalendarRemoveOutline : mdiCashEdit" />
                        </template>
                        <v-list-item-title>{{ formatMonth(item.year, item.month) }}</v-list-item-title>
                        <v-list-item-subtitle>
                            {{ item.action === 'skip' ? tt('Month skipped') : tt('format.misc.monthAmountChangedTo', { amount: formatCents(item.amount) }) }}
                        </v-list-item-subtitle>
                        <template #append>
                            <v-btn color="default" density="comfortable" variant="text" :prepend-icon="mdiDeleteOutline"
                                   :loading="removing[item.id]" :disabled="submitting" @click="remove(item)">
                                {{ tt('Remove') }}
                            </v-btn>
                        </template>
                    </v-list-item>
                </v-list>
            </v-card-text>
            <v-card-actions class="justify-end">
                <v-btn variant="text" :disabled="submitting" @click="show = false">{{ tt('Close') }}</v-btn>
                <v-btn data-enter-submit color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useAccountsStore } from '@/stores/account.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { TransactionTemplate } from '@/models/transaction_template.ts';
import type { ScheduleOverrideAction, ScheduleOverrideResponse } from '@/models/finance_schedule.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { getYearMonthDayDateTime } from '@/lib/datetime.ts';

import { mdiCalendarRemoveOutline, mdiCashEdit, mdiDeleteOutline } from '@mdi/js';

const emit = defineEmits<{
    (e: 'changed'): void;
}>();

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const accountsStore = useAccountsStore();
const desktopPageStore = useDesktopPageStore();

const show = ref<boolean>(false);
const loading = ref<boolean>(false);
const submitting = ref<boolean>(false);
const template = ref<TransactionTemplate | null>(null);
const action = ref<ScheduleOverrideAction>('skip');
const month = ref<string>('');
const amount = ref<number>(0);
const overrides = ref<ScheduleOverrideResponse[]>([]);
const removing = ref<Record<string, boolean>>({});

const currency = computed<string>(() => template.value ? (accountsStore.allAccountsMap[template.value.sourceAccountId]?.currency ?? '') : '');
const minMonth = computed<string>(() => toMonthText(currentYearMonth()));
const templateOverrides = computed<ScheduleOverrideResponse[]>(() => overrides.value.filter(item => item.templateId === template.value?.id));

const selectedMonth = computed<{ year: number, month: number } | null>(() => {
    const match = /^(\d{4})-(\d{2})$/.exec(month.value);

    if (!match) {
        return null;
    }

    const year = Number(match[1]);
    const m = Number(match[2]);
    const now = currentYearMonth();

    if (m < 1 || m > 12 || year * 12 + m < now.year * 12 + now.month) {
        return null;
    }

    return { year, month: m };
});

const canSubmit = computed<boolean>(() => {
    if (!template.value || !selectedMonth.value) {
        return false;
    }

    if (action.value === 'amount') {
        return Number.isInteger(amount.value) && amount.value > 0 && amount.value <= TRANSACTION_MAX_AMOUNT;
    }

    return true;
});

function currentYearMonth(): { year: number, month: number } {
    const now = new Date();
    return { year: now.getFullYear(), month: now.getMonth() + 1 };
}

function nextYearMonth(): { year: number, month: number } {
    const now = new Date();
    const next = new Date(now.getFullYear(), now.getMonth() + 1, 1);
    return { year: next.getFullYear(), month: next.getMonth() + 1 };
}

function toMonthText(value: { year: number, month: number }): string {
    return `${value.year}-${String(value.month).padStart(2, '0')}`;
}

function formatMonth(year: number, m: number): string {
    return formatDateTimeToGregorianLikeLongYearMonth(getYearMonthDayDateTime(year, m, 1));
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), currency.value);
}

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

    if (e?.response?.data?.errorMessage) {
        desktopPageStore.addErrorToast({ error: e.response.data as never });
    } else if (!e?.processed) {
        desktopPageStore.addErrorToast(fallback);
    }
}

function loadOverrides(): Promise<void> {
    const now = currentYearMonth();
    loading.value = true;

    return services.getScheduleOverrides({ fromYear: now.year, fromMonth: now.month }).then(response => {
        overrides.value = response.data?.result ?? [];
    }).catch(error => {
        handleError(error, 'Unable to retrieve changed months');
    }).finally(() => {
        loading.value = false;
    });
}

function open(target: TransactionTemplate, initialAction: ScheduleOverrideAction): void {
    template.value = target;
    action.value = initialAction;
    month.value = toMonthText(nextYearMonth());
    amount.value = target.sourceAmount;
    overrides.value = [];
    show.value = true;
    loadOverrides();
}

function submit(): void {
    const target = template.value;
    const selected = selectedMonth.value;

    if (!canSubmit.value || !target || !selected) {
        return;
    }

    submitting.value = true;

    services.addScheduleOverride({
        templateId: target.id,
        year: selected.year,
        month: selected.month,
        action: action.value,
        amount: action.value === 'amount' ? amount.value : 0
    }).then(() => {
        desktopPageStore.addToast('Month change saved');
        emit('changed');
        return loadOverrides();
    }).catch(error => {
        handleError(error, 'Unable to save month change');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(item: ScheduleOverrideResponse): void {
    removing.value[item.id] = true;

    services.deleteScheduleOverride({ id: item.id }).then(() => {
        desktopPageStore.addToast('Month change removed');
        emit('changed');
        return loadOverrides();
    }).catch(error => {
        handleError(error, 'Unable to remove month change');
    }).finally(() => {
        removing.value[item.id] = false;
    });
}

defineExpose({
    open
});
</script>
