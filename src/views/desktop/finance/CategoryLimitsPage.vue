<template>
    <main-page-layout no-navbar>
        <template #page-actions>
            <ExplainTip class="ms-2" :title="tt('Category Limits')" :text="tt('explain.limits')" />
            <v-btn density="compact" color="default" variant="text" class="ms-2"
                   :aria-label="tt('Refresh')" :icon="true" :disabled="loading || submitting"
                   :loading="loading" @click="reload">
                <template #loader>
                    <v-progress-circular indeterminate size="20"/>
                </template>
                <v-icon :icon="mdiRefresh" size="24" />
                <v-tooltip activator="parent">{{ tt('Refresh') }}</v-tooltip>
            </v-btn>
            <v-btn color="primary" variant="tonal" rounded="pill" :prepend-icon="mdiPlus"
                   :disabled="loading || submitting" data-tour="new" @click="openAddDialog">{{ tt('New limit') }}</v-btn>
        </template>

        <template #page-filters>
            <div class="d-flex align-center">
                <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('Previous month')"
                       :disabled="loading" @click="changeMonth(-1)">
                    <v-icon :icon="mdiChevronLeft" />
                    <v-tooltip activator="parent">{{ tt('Previous month') }}</v-tooltip>
                </v-btn>
                <span class="text-subtitle-1 mx-2 limits-month-label">{{ monthLabel }}</span>
                <v-btn density="comfortable" variant="text" :icon="true" :aria-label="tt('Next month')"
                       :disabled="loading" @click="changeMonth(1)">
                    <v-icon :icon="mdiChevronRight" />
                    <v-tooltip activator="parent">{{ tt('Next month') }}</v-tooltip>
                </v-btn>
                <v-btn class="ms-2" variant="outlined" color="default" :disabled="loading || isCurrentMonth"
                       @click="goToCurrentMonth">{{ tt('Current month') }}</v-btn>
            </div>
        </template>

        <template #content>
            <v-row class="match-height">
                <v-col cols="12">
                    <v-card>
                        <v-card-text>
                            <div class="text-medium-emphasis mb-4">{{ tt('limitsPageHint') }}</div>

                            <v-alert class="mb-4" type="info" variant="tonal" density="compact" v-if="otherCurrencyExcluded">
                                {{ tt('limitsOtherCurrencyExcluded') }}
                            </v-alert>

                            <EmptyState illustration="gauge" :title="tt('No limits for this month')" :hint="tt('emptyStateLimitsHint')"
                                        v-if="!loading && items.length < 1" />

                            <v-row aria-hidden="true" v-if="loading && items.length < 1">
                                <v-col cols="12" md="6" lg="4" :key="index" v-for="index in 3">
                                    <v-skeleton-loader class="ebk-inner-card limits-skeleton" type="list-item-avatar-two-line, article" />
                                </v-col>
                            </v-row>

                            <v-row ref="grid" :class="{ 'limits-grown': grown }">
                                <v-col cols="12" md="6" lg="4" :key="item.categoryId" v-for="item in sortedItems">
                                    <v-card variant="flat" class="ebk-inner-card limits-card h-100">
                                        <v-card-item>
                                            <template #prepend>
                                                <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(CategoryType.Expense)}`">
                                                    <ItemIcon size="22px" :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                                                              :icon-id="getCategory(item.categoryId)?.icon ?? ''"></ItemIcon>
                                                </span>
                                            </template>
                                            <v-card-title class="text-wrap">{{ getCategoryTitle(item.categoryId) }}</v-card-title>
                                            <v-card-subtitle>{{ getValidFromText(item) }}</v-card-subtitle>
                                            <template #append>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Edit')"
                                                       :disabled="submitting" @click="openEditDialog(item)">
                                                    <v-icon :icon="mdiPencilOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Edit') }}</v-tooltip>
                                                </v-btn>
                                                <v-btn density="compact" variant="text" :icon="true" :aria-label="tt('Delete')"
                                                       :disabled="submitting" @click="remove(item)">
                                                    <v-icon :icon="mdiDeleteOutline" size="20" />
                                                    <v-tooltip activator="parent">{{ tt('Delete') }}</v-tooltip>
                                                </v-btn>
                                            </template>
                                        </v-card-item>
                                        <v-card-text>
                                            <div class="d-flex align-center justify-space-between mb-1">
                                                <span class="text-h6">{{ formatCents(item.spent) }} / {{ formatCents(item.limit) }}</span>
                                                <span :class="`text-${getLimitLevelColor(item.level)}`">{{ formatPercent(item.percent) }}</span>
                                            </div>
                                            <v-progress-linear height="6" rounded class="ebk-bar"
                                                               :color="getLimitLevelColor(item.level)"
                                                               :model-value="getLimitProgressValue(item.percent)" />
                                            <div class="d-flex justify-space-between mt-3" v-if="item.remaining >= 0">
                                                <span class="text-medium-emphasis">{{ tt('Remaining') }}</span>
                                                <span>{{ formatCents(item.remaining) }}</span>
                                            </div>
                                            <div class="d-flex justify-space-between mt-3 text-error" v-else>
                                                <span>{{ tt('Over the limit') }}</span>
                                                <span>{{ formatCents(-item.remaining) }}</span>
                                            </div>
                                            <div class="text-body-2 text-medium-emphasis mt-3" v-if="getReferenceText(item, tt, formatPercent)">
                                                {{ getReferenceText(item, tt, formatPercent) }}
                                            </div>
                                        </v-card-text>
                                    </v-card>
                                </v-col>
                            </v-row>
                            <div class="text-caption text-medium-emphasis mt-4" v-if="referenceSource">
                                {{ tt('limitsReferenceSource', { source: referenceSource, date: referenceDate }) }}
                            </div>
                        </v-card-text>
                    </v-card>
                </v-col>
            </v-row>

            <v-dialog width="520" v-model="showDialog">
                <v-card class="pa-2">
                    <template #title>{{ editing ? tt('Edit limit') : tt('New limit') }}</template>
                    <v-card-text>
                        <v-form>
                            <v-row>
                                <v-col cols="12">
                                    <v-select :label="tt('Category')" item-title="title" item-value="id"
                                              :disabled="editing" :items="availableCategories" v-model="form.categoryId" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <amount-input :label="tt('Monthly limit')" :currency="defaultCurrency" :show-currency="true"
                                                  :persistent-placeholder="true" v-model="form.amount" />
                                </v-col>
                                <v-col cols="12" sm="6">
                                    <v-text-field :label="tt('Valid from')" type="month" v-model="form.validFrom" />
                                </v-col>
                            </v-row>
                        </v-form>
                        <div class="d-flex align-center flex-wrap ga-2 mb-3" v-if="average">
                            <span>{{ tt('format.misc.limitAverage', { months: average.months, amount: formatCents(average.amount) }) }}</span>
                            <v-btn size="small" variant="tonal" color="primary" @click="form.amount = average.amount">{{ tt('Use this value') }}</v-btn>
                        </div>
                        <div class="text-medium-emphasis">{{ tt('limitValidFromHint') }}</div>
                    </v-card-text>
                    <v-card-actions class="justify-end">
                        <v-btn variant="text" :disabled="submitting" @click="showDialog = false">{{ tt('Cancel') }}</v-btn>
                        <v-btn color="primary" variant="flat" :loading="submitting" :disabled="!canSubmit || submitting" @click="submit">{{ tt('Save') }}</v-btn>
                    </v-card-actions>
                </v-card>
            </v-dialog>

            <confirm-dialog ref="confirmDialog"/>
        </template>
    </main-page-layout>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/desktop/ExplainTip.vue';
import { getReferenceText } from '@/lib/finance_reference.ts';
import EmptyState from '@/components/common/EmptyState.vue';
import { ref, computed, watch, nextTick, onMounted, onUnmounted, useTemplateRef } from 'vue';

import ConfirmDialog from '@/components/desktop/ConfirmDialog.vue';

import { useI18n } from '@/locales/helpers.ts';

import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useUserStore } from '@/stores/user.ts';
import { useDesktopPageStore } from '@/stores/desktopPage.ts';

import { CategoryType } from '@/core/category.ts';
import { getCategoryTone } from '@/lib/tone.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import services from '@/lib/services.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import { parseDateTimeFromUnixTimeWithBrowserTimezone } from '@/lib/datetime.ts';
import {
    type LimitYearMonth,
    getCurrentLimitYearMonth,
    shiftLimitYearMonth,
    getLimitLevelColor,
    getLimitProgressValue,
    sortLimitItemsByUrgency
} from '@/lib/finance/limits.ts';
import { useCategoryLimitAverage } from '@/lib/finance_limit_average.ts';

import {
    mdiPlus,
    mdiRefresh,
    mdiChevronLeft,
    mdiChevronRight,
    mdiPencilOutline,
    mdiDeleteOutline
} from '@mdi/js';

type ConfirmDialogType = InstanceType<typeof ConfirmDialog>;

interface CategoryOption {
    id: string;
    title: string;
}

interface LimitForm {
    categoryId: string;
    amount: number;
    validFrom: string; // yyyy-MM
}

const { tt, formatAmountToLocalizedNumeralsWithCurrency, formatPercentToLocalizedNumerals, formatDateTimeToGregorianLikeLongYearMonth } = useI18n();

const categoriesStore = useTransactionCategoriesStore();
const userStore = useUserStore();
const desktopPageStore = useDesktopPageStore();

const confirmDialog = useTemplateRef<ConfirmDialogType>('confirmDialog');

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const viewedMonth = ref<LimitYearMonth>(getCurrentLimitYearMonth());
const items = ref<CategoryLimitStatusItem[]>([]);
const otherCurrencyExcluded = ref<boolean>(false);
const referenceSource = ref<string>('');
const referenceDate = ref<string>('');
const showDialog = ref<boolean>(false);
const editing = ref<boolean>(false);
const form = ref<LimitForm>(emptyForm());

const grid = useTemplateRef<{ $el: HTMLElement }>('grid');

// The bars fill up once, when the cards arrive. After that they only go from the old value to the
// new one, also when a card changes place in the list.
const GROW_DURATION: number = 600;
const grown = ref<boolean>(false);
let grownTimer: number = 0;
let shownMonth: LimitYearMonth = viewedMonth.value;

// Over the limit first, then close to it, then the rest.
const sortedItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value));

const average = useCategoryLimitAverage(() => form.value.categoryId, () => showDialog.value);

const defaultCurrency = computed<string>(() => userStore.currentUserDefaultCurrency);

const monthLabel = computed<string>(() => formatYearMonth(viewedMonth.value));

const isCurrentMonth = computed<boolean>(() => {
    const now = getCurrentLimitYearMonth();
    return now.year === viewedMonth.value.year && now.month === viewedMonth.value.month;
});

// Primary categories and their subcategories, like the category list. A limit on a primary
// category counts the expenses of all its subcategories.
const availableCategories = computed<CategoryOption[]>(() => {
    const result: CategoryOption[] = [];
    const primaries = categoriesStore.allTransactionCategories[CategoryType.Expense] ?? [];

    for (const primary of primaries) {
        if (primary.hidden) {
            continue;
        }

        result.push({ id: primary.id, title: primary.name });

        for (const sub of primary.subCategories ?? []) {
            if (!sub.hidden) {
                result.push({ id: sub.id, title: `${primary.name} › ${sub.name}` });
            }
        }
    }

    // A limit can outlive its category being hidden: keep the edited one in the list so it shows its name.
    if (editing.value && form.value.categoryId && !result.some(option => option.id === form.value.categoryId)) {
        result.push({ id: form.value.categoryId, title: getCategoryTitle(form.value.categoryId) });
    }

    return result;
});

const formValidFrom = computed<LimitYearMonth | null>(() => parseYearMonth(form.value.validFrom));

const canSubmit = computed<boolean>(() => {
    const f = form.value;
    return !!f.categoryId && !!formValidFrom.value
        && Number.isInteger(f.amount) && f.amount >= 1 && f.amount <= TRANSACTION_MAX_AMOUNT;
});

function toMonthInputValue(value: LimitYearMonth): string {
    return `${value.year}-${String(value.month).padStart(2, '0')}`;
}

function parseYearMonth(text: string): LimitYearMonth | null {
    const match = /^(\d{4})-(\d{2})$/.exec(text);

    if (!match) {
        return null;
    }

    const year = Number(match[1]);
    const month = Number(match[2]);

    return year >= 2000 && year <= 2100 && month >= 1 && month <= 12 ? { year, month } : null;
}

function emptyForm(): LimitForm {
    return {
        categoryId: '',
        amount: 0,
        validFrom: toMonthInputValue(viewedMonth?.value ?? getCurrentLimitYearMonth())
    };
}

function formatYearMonth(value: LimitYearMonth): string {
    const unixTime = Math.floor(new Date(value.year, value.month - 1, 1).getTime() / 1000);
    return formatDateTimeToGregorianLikeLongYearMonth(parseDateTimeFromUnixTimeWithBrowserTimezone(unixTime));
}

function getCategory(categoryId: string) {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function getCategoryTitle(categoryId: string): string {
    const category = categoriesStore.allTransactionCategoriesMap[categoryId];

    if (!category) {
        return '';
    }

    const parent = category.parentId && category.parentId !== '0' ? categoriesStore.allTransactionCategoriesMap[category.parentId] : undefined;

    return parent ? `${parent.name} › ${category.name}` : category.name;
}

function getValidFromText(item: CategoryLimitStatusItem): string {
    return tt('format.misc.limitValidFrom', { month: formatYearMonth({ year: item.validFromYear, month: item.validFromMonth }) });
}

function formatCents(cents: number): string {
    return formatAmountToLocalizedNumeralsWithCurrency(parseBigDecimal(cents), defaultCurrency.value);
}

function formatPercent(percent: number): string {
    return formatPercentToLocalizedNumerals(percent, 1, '<0.1');
}

function handleError(error: unknown, fallback: string): void {
    const e = error as { response?: { data?: { errorMessage?: string } }, processed?: boolean };

    if (e?.response?.data?.errorMessage) {
        desktopPageStore.addErrorToast({ error: e.response.data as never });
    } else if (!e?.processed) {
        desktopPageStore.addErrorToast(fallback);
    }
}

function reload(): Promise<void> {
    loading.value = true;
    const month = viewedMonth.value;

    return Promise.all([
        categoriesStore.loadAllCategories({ force: false }),
        services.getCategoryLimitMonthStatus(month)
    ]).then(([, response]) => {
        if (month !== viewedMonth.value) {
            return; // the user switched months while this was loading
        }

        items.value = response.data?.result?.items ?? [];
        otherCurrencyExcluded.value = !!response.data?.result?.otherCurrencyExcluded;
        referenceSource.value = items.value.some(i => i.comparison) ? (response.data?.result?.referenceSource ?? '') : '';
        referenceDate.value = response.data?.result?.referenceDate ?? '';
        fadeInOtherMonth(month);
    }).catch(error => {
        // Never leave another month's cards under this month's title.
        if (month === viewedMonth.value) {
            items.value = [];
            otherCurrencyExcluded.value = false;
        }
        handleError(error, 'Unable to retrieve limits');
    }).finally(() => {
        loading.value = false;
    });
}

// Another month fades in as a whole, without the sequence of an arriving screen.
function fadeInOtherMonth(month: LimitYearMonth): void {
    if (month === shownMonth) {
        return;
    }

    shownMonth = month;

    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    nextTick(() => grid.value?.$el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 160, easing: 'ease' }));
}

function changeMonth(months: number): void {
    viewedMonth.value = shiftLimitYearMonth(viewedMonth.value, months);
    reload();
}

function goToCurrentMonth(): void {
    viewedMonth.value = getCurrentLimitYearMonth();
    reload();
}

function openAddDialog(): void {
    editing.value = false;
    form.value = emptyForm();
    showDialog.value = true;
}

// Editing sets a new amount from the chosen month on (default: the month being viewed).
// Older months keep the limit they had.
function openEditDialog(item: CategoryLimitStatusItem): void {
    editing.value = true;
    form.value = {
        categoryId: item.categoryId,
        amount: item.limit,
        validFrom: toMonthInputValue(viewedMonth.value)
    };
    showDialog.value = true;
}

function submit(): void {
    const validFrom = formValidFrom.value;

    if (!canSubmit.value || !validFrom) {
        return;
    }

    submitting.value = true;

    services.saveCategoryLimit({
        categoryId: form.value.categoryId,
        amount: form.value.amount,
        validFromYear: validFrom.year,
        validFromMonth: validFrom.month
    }).then(() => {
        showDialog.value = false;
        desktopPageStore.addToast('Limit saved');
        return reload();
    }).catch(error => {
        handleError(error, 'Unable to save limit');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(item: CategoryLimitStatusItem): void {
    confirmDialog.value?.open('limitDeleteConfirm').then(() => {
        submitting.value = true;

        return services.deleteCategoryLimit({ id: item.limitId, allVersions: true }).then(() => {
            desktopPageStore.addToast('Limit deleted');
            return reload();
        }).catch(error => {
            handleError(error, 'Unable to delete limit');
        }).finally(() => {
            submitting.value = false;
        });
    }).catch(() => {
        // dialog cancelled
    });
}

watch(() => items.value.length > 0, hasItems => {
    if (hasItems && !grownTimer) {
        grownTimer = window.setTimeout(() => grown.value = true, GROW_DURATION);
    }
});

onMounted(() => {
    reload();
});

onUnmounted(() => {
    window.clearTimeout(grownTimer);
});
</script>

<style>
.limits-month-label {
    min-width: 140px;
    text-align: center;
}
</style>

<style scoped>
.limits-skeleton {
    border-radius: 24px;
}

.limits-grown :deep(.v-progress-linear__determinate) {
    animation: none;
}

@media (prefers-reduced-motion: no-preference) {
    /* The cards rise one after the other when the screen is opened from the menu. */
    html[data-ebk-nav='enter'] .limits-card {
        animation: ebk-rise 240ms var(--ebk-ease-in) backwards;
        animation-delay: calc((var(--ebk-step, 0) + 1) * 30ms);
    }

    .limits-card :deep(.v-progress-linear__determinate) {
        transition: width 500ms var(--ebk-ease-slide), background-color 200ms ease;
    }
}
</style>
