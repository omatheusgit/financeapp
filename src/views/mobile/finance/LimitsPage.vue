<template>
    <f7-page ptr class="limits-page" @ptr:refresh="reload">
        <f7-navbar>
            <f7-nav-left :back-link="tt('Back')"></f7-nav-left>
            <f7-nav-title :title="tt('Spending limits')"></f7-nav-title>
            <f7-nav-right>
                <ExplainTip :title="tt('Spending limits')" :text="tt('explain.limits')" />
                <f7-link icon-f7="plus" :aria-label="tt('New limit')" @click="openForm()"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <section-tabs current="/finance/limits" />

        <template #fixed>
            <main-tab-bar active="menu" />
        </template>

        <f7-block class="finance-month-switcher margin-vertical-half">
            <f7-link icon-f7="chevron_left" :aria-label="tt('Previous month')" @click="changeMonth(-1)"></f7-link>
            <span class="finance-month-label">{{ monthLabel }}</span>
            <f7-link icon-f7="chevron_right" :aria-label="tt('Next month')" @click="changeMonth(1)"></f7-link>
        </f7-block>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="otherCurrencyExcluded">{{ tt('limitsOtherCurrencyExcluded') }}</f7-block>

        <f7-list strong inset dividers ref="list" class="limits-list margin-vertical-half" :class="{ 'skeleton-text': loading && !items.length, 'limits-grown': grown }">
            <template v-if="loading && !items.length">
                <f7-list-item aria-hidden="true" class="limits-skeleton" title="Category name" :key="index" v-for="index in 3">
                    <template #media><span class="ebk-tone-badge"></span></template>
                    <template #footer>
                        <div>0000,00 / 0000,00</div>
                        <f7-progressbar class="margin-top-half" :progress="0" />
                        <div class="margin-top-half">Remaining amount</div>
                    </template>
                </f7-list-item>
            </template>
            <f7-list-item v-if="!loading && !items.length">
                <template #inner>
                    <EmptyState class="finance-empty-state" illustration="gauge" :title="tt('No limits for this month')" :hint="tt('emptyStateLimitsHint')" />
                </template>
            </f7-list-item>
            <f7-list-item swipeout class="finance-progress-item limits-row" :key="item.categoryId" v-for="(item, index) in sortedItems"
                          :style="{ '--limits-step': Math.min(index + 1, 4) }"
                          :title="getCategoryTitle(item.categoryId)" @click="openForm(item)">
                <template #media>
                    <span class="ebk-tone-badge" :class="`ebk-tone--${getCategoryTone(getCategory(item.categoryId)?.type ?? CategoryType.Expense)}`">
                        <ItemIcon :icon-type="getCategoryIconType(getCategory(item.categoryId)?.iconType)"
                                  :icon-id="getCategory(item.categoryId)?.icon ?? ''" :color="getCategory(item.categoryId)?.color" />
                    </span>
                </template>
                <template #after>
                    <span :class="levelTextClass(item.level)">{{ formatPercentToLocalizedNumerals(item.percent, 0, '<1') }}</span>
                </template>
                <template #footer>
                    <div>{{ formatCents(item.spent) }} / {{ formatCents(item.limit) }}</div>
                    <f7-progressbar class="margin-top-half ebk-tone-bar--primary" :progress="getLimitProgressValue(item.percent)"
                                    :style="{ '--f7-progressbar-progress-color': levelBarColor(item.level) }" />
                    <div class="margin-top-half" :class="{ 'finance-text-over': item.remaining < 0 }">
                        {{ item.remaining < 0 ? tt('format.misc.limitOverBy', { amount: formatCents(-item.remaining) }) : tt('format.misc.limitRemaining', { amount: formatCents(item.remaining) }) }}
                    </div>
                    <div class="margin-top-half text-color-gray" v-if="getReferenceText(item, tt, formatPercentOne)">
                        {{ getReferenceText(item, tt, formatPercentOne) }}
                    </div>
                </template>
                <f7-swipeout-actions right>
                    <f7-swipeout-button color="red" :text="tt('Delete')" @click="remove(item)"></f7-swipeout-button>
                </f7-swipeout-actions>
            </f7-list-item>
        </f7-list>

        <f7-block class="margin-vertical-half text-color-gray finance-page-hint" v-if="referenceSource">{{ tt('limitsReferenceSource', { source: referenceSource, date: referenceDate }) }}</f7-block>
        <f7-block class="margin-vertical-half text-color-gray finance-page-hint">{{ tt('limitsPageHint') }}</f7-block>

        <f7-popup push swipe-to-close :opened="showForm" @popup:closed="showForm = false">
            <f7-page>
                <f7-navbar>
                    <f7-nav-left><f7-link popup-close :text="tt('Cancel')"></f7-link></f7-nav-left>
                    <f7-nav-title :title="editing ? tt('Edit limit') : tt('New limit')"></f7-nav-title>
                    <f7-nav-right>
                        <f7-link :class="{ disabled: !canSubmit || submitting }" :text="tt('Save')" @click="submit"></f7-link>
                    </f7-nav-right>
                </f7-navbar>
                <f7-list strong inset dividers>
                    <f7-list-input type="select" :label="tt('Category')" :disabled="editing"
                                   :value="form.categoryId" @change="form.categoryId = $event.target.value">
                        <option value="">-</option>
                        <option :key="option.id" :value="option.id" v-for="option in availableCategories">{{ option.title }}</option>
                    </f7-list-input>
                    <f7-list-input type="text" inputmode="decimal" :label="tt('Monthly limit')"
                                   :value="form.amountText" @input="form.amountText = $event.target.value" />
                    <f7-list-input type="month" :label="tt('Valid from')"
                                   :value="form.validFrom" @input="form.validFrom = $event.target.value" />
                </f7-list>
                <f7-block class="margin-vertical-half" v-if="average">
                    <div>{{ tt('format.misc.limitAverage', { months: average.months, amount: formatCents(average.amount) }) }}</div>
                    <f7-button small tonal class="margin-top-half" @click="useAverage">{{ tt('Use this value') }}</f7-button>
                </f7-block>
                <f7-block class="text-color-gray">{{ tt('limitValidFromHint') }}</f7-block>
            </f7-page>
        </f7-popup>
    </f7-page>
</template>

<script setup lang="ts">
import ExplainTip from '@/components/mobile/ExplainTip.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import EmptyState from '@/components/common/EmptyState.vue';
import { getReferenceText } from '@/lib/finance_reference.ts';
import { ref, computed, watch, nextTick, onBeforeUnmount, useTemplateRef, type ComponentPublicInstance } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';
import { useMobileFinancePage } from './financePageHelpers.ts';

import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import { CategoryType } from '@/core/category.ts';
import { TRANSACTION_MAX_AMOUNT } from '@/consts/transaction.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import type { CategoryLimitLevel, CategoryLimitStatusItem } from '@/models/finance_limit.ts';

import services from '@/lib/services.ts';
import { getCategoryIconType } from '@/lib/icon.ts';
import { getLimitProgressValue, sortLimitItemsByUrgency } from '@/lib/finance/limits.ts';
import { parseAmountTextToCents } from '@/lib/finance_amount_text.ts';
import { useCategoryLimitAverage } from '@/lib/finance_limit_average.ts';
import { getCategoryTone } from '@/lib/tone.ts';

interface LimitForm {
    categoryId: string;
    amountText: string;
    validFrom: string; // yyyy-MM
}

const { formatPercentToLocalizedNumerals } = useI18n();
const formatPercentOne = (v: number): string => formatPercentToLocalizedNumerals(v, 1, '<0.1');
const { showConfirm } = useI18nUIComponents();
const { tt, showToast, year, month, monthLabel, shiftMonth, formatCents, handleError } = useMobileFinancePage();

const categoriesStore = useTransactionCategoriesStore();

const loading = ref<boolean>(true);
const submitting = ref<boolean>(false);
const items = ref<CategoryLimitStatusItem[]>([]);
const otherCurrencyExcluded = ref<boolean>(false);
const referenceSource = ref<string>('');
const referenceDate = ref<string>('');
const showForm = ref<boolean>(false);
const editing = ref<boolean>(false);
const form = ref<LimitForm>({ categoryId: '', amountText: '', validFrom: '' });

const list = useTemplateRef<ComponentPublicInstance>('list');

// The bars fill up once, when the rows arrive. After that they only go from the old value to the
// new one, also when a row changes place in the list.
const GROW_DURATION: number = 600;
const grown = ref<boolean>(false);
let grownTimer: number = 0;
let shownMonth: string = `${year.value}-${month.value}`;

const sortedItems = computed<CategoryLimitStatusItem[]>(() => sortLimitItemsByUrgency(items.value));

const availableCategories = computed<{ id: string, title: string }[]>(() => {
    const result: { id: string, title: string }[] = [];

    for (const primary of categoriesStore.allTransactionCategories[CategoryType.Expense] ?? []) {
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
    const editedId = form.value.categoryId;

    if (editing.value && editedId && !result.some(option => option.id === editedId)) {
        result.push({ id: editedId, title: categoriesStore.allTransactionCategoriesMap[editedId]?.name ?? '' });
    }

    return result;
});

const average = useCategoryLimitAverage(() => form.value.categoryId, () => showForm.value);

function useAverage(): void {
    if (average.value) {
        form.value.amountText = (average.value.amount / 100).toFixed(2).replace('.', ',');
    }
}

const formAmount = computed<number | null>(() => parseAmountTextToCents(form.value.amountText));
const formValidFrom = computed<{ year: number, month: number } | null>(() => {
    const match = /^(\d{4})-(\d{2})$/.exec(form.value.validFrom);
    const y = match ? Number(match[1]) : 0;
    const m = match ? Number(match[2]) : 0;
    return y >= 2000 && y <= 2100 && m >= 1 && m <= 12 ? { year: y, month: m } : null;
});
const canSubmit = computed<boolean>(() => !!form.value.categoryId && !!formValidFrom.value
    && formAmount.value !== null && formAmount.value >= 1 && formAmount.value <= TRANSACTION_MAX_AMOUNT);

function getCategory(categoryId: string): TransactionCategory | undefined {
    return categoriesStore.allTransactionCategoriesMap[categoryId];
}

function getCategoryTitle(categoryId: string): string {
    const category = getCategory(categoryId);
    const parent = category?.parentId && category.parentId !== '0' ? getCategory(category.parentId) : undefined;
    return category ? (parent ? `${parent.name} › ${category.name}` : category.name) : '';
}

function levelTextClass(level: CategoryLimitLevel): string {
    return level === 'over' ? 'finance-text-over' : level === 'warning' ? 'finance-text-warning' : 'finance-text-ok';
}

function levelBarColor(level: CategoryLimitLevel): string {
    return level === 'over' ? 'var(--f7-color-red)' : level === 'warning' ? '#f2b134' : '';
}

function monthInputValue(): string {
    return `${year.value}-${String(month.value).padStart(2, '0')}`;
}

function reload(done?: () => void): void {
    loading.value = true;
    const requested = { year: year.value, month: month.value };

    Promise.all([
        categoriesStore.loadAllCategories({ force: false }),
        services.getCategoryLimitMonthStatus(requested)
    ]).then(([, response]) => {
        if (requested.year !== year.value || requested.month !== month.value) {
            return;
        }

        items.value = response.data?.result?.items ?? [];
        otherCurrencyExcluded.value = !!response.data?.result?.otherCurrencyExcluded;
        referenceSource.value = items.value.some(i => i.comparison) ? (response.data?.result?.referenceSource ?? '') : '';
        referenceDate.value = response.data?.result?.referenceDate ?? '';
        fadeInOtherMonth();
    }).catch(error => {
        // Never leave another month's cards under this month's title.
        if (requested.year === year.value && requested.month === month.value) {
            items.value = [];
            otherCurrencyExcluded.value = false;
        }
        handleError(error, 'Unable to retrieve limits');
    }).finally(() => {
        loading.value = false;
        done?.();
    });
}

// Another month fades in as a whole, without the sequence of an arriving screen.
function fadeInOtherMonth(): void {
    const viewed = `${year.value}-${month.value}`;

    if (viewed === shownMonth) {
        return;
    }

    shownMonth = viewed;

    if (document.documentElement.classList.contains('ebk-still') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    nextTick(() => list.value?.$el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 160, easing: 'ease' }));
}

function changeMonth(delta: number): void {
    shiftMonth(delta);
    reload();
}

function openForm(item?: CategoryLimitStatusItem): void {
    editing.value = !!item;
    form.value = {
        categoryId: item?.categoryId ?? '',
        amountText: item ? (item.limit / 100).toFixed(2).replace('.', ',') : '',
        validFrom: monthInputValue()
    };
    showForm.value = true;
}

function submit(): void {
    const validFrom = formValidFrom.value;
    const amount = formAmount.value;

    if (!canSubmit.value || !validFrom || amount === null) {
        return;
    }

    submitting.value = true;

    services.saveCategoryLimit({
        categoryId: form.value.categoryId,
        amount: amount,
        validFromYear: validFrom.year,
        validFromMonth: validFrom.month
    }).then(() => {
        showForm.value = false;
        showToast('Limit saved');
        reload();
    }).catch(error => {
        handleError(error, 'Unable to save limit');
    }).finally(() => {
        submitting.value = false;
    });
}

function remove(item: CategoryLimitStatusItem): void {
    showConfirm('limitDeleteConfirm', () => {
        services.deleteCategoryLimit({ id: item.limitId, allVersions: true }).then(() => {
            showToast('Limit deleted');
            reload();
        }).catch(error => {
            handleError(error, 'Unable to delete limit');
        });
    });
}

watch(() => items.value.length > 0, hasItems => {
    if (hasItems && !grownTimer) {
        grownTimer = window.setTimeout(() => grown.value = true, GROW_DURATION);
    }
});

onBeforeUnmount(() => window.clearTimeout(grownTimer));

reload();
</script>

<style>
@media (prefers-reduced-motion: no-preference) {
    /* The month row and then each limit rise when the screen is opened: all in place within 360ms. */
    :root:not(.ebk-still) .limits-page:not([data-ebk-entered], [data-ebk-slide]) .page-content {
        > .finance-month-switcher {
            animation: ebk-rise 240ms var(--ebk-enter) backwards;
        }

        > .limits-list {
            animation: none;
        }

        .limits-row {
            animation: ebk-rise 240ms var(--ebk-enter) calc(var(--limits-step) * 30ms) backwards;
        }
    }

    :root:not(.ebk-still) .limits-page .limits-list .progressbar > span {
        transition: transform 500ms var(--ebk-glide), background-color 200ms ease;
    }

    :root:not(.ebk-still) .limits-page .limits-grown .progressbar > span {
        animation: none;
    }
}
</style>
