// State and sentences of "Build your own" (Reports). The calculations are in lib/finance_report_builder.ts;
// the phone screen reuses this file.
import { type Ref, computed, ref, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useExchangeRatesStore } from '@/stores/exchangeRates.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';

import type { BigDecimal } from '@/core/numeral.ts';
import { CategoryType } from '@/core/category.ts';
import { TimezoneTypeForStatistics } from '@/core/timezone.ts';

import { getTodayLastUnixTime, parseDateTimeFromKnownDateTimeFormat } from '@/lib/datetime.ts';
import { KnownDateTimeFormat } from '@/core/datetime.ts';
import { type DayTotals, getDailyTotals, getFirstEntryDate } from '@/lib/finance_reports.ts';
import {
    type BuilderMonths,
    type BuilderQuery,
    type BuilderView,
    type ReadyQuestion,
    DEFAULT_BUILDER_QUERY,
    LOW_DATA_DAYS,
    buildReport,
    getExcludedCategoryIds,
    getReadyQuestions,
    toggleWeekday
} from '@/lib/finance_report_builder.ts';
import services from '@/lib/services.ts';
import logger from '@/lib/logger.ts';

export interface ReportBuilderSource {
    readonly today: string;
    readonly minDate: string;
    /** Daily totals of every category, as the rest of the page shows them. */
    readonly dailyTotals: Readonly<Ref<Map<string, DayTotals>>>;
    /** Top-level expense categories with spending in the last 12 months, biggest first. */
    readonly topCategoryIds: Readonly<Ref<string[]>>;
    formatAmount(value: BigDecimal): string;
    formatMonth(month: string): string;
    formatDate(date: string): string;
    /** Accounts of the scope the page shows. */
    getScopeAmountsFilter(): { personalView: boolean, excludeAccountIds: string[] };
}

export interface BuilderBar {
    readonly key: string;
    readonly label: string;
    readonly value: string;
    readonly percent: number;
    readonly highlight: boolean;
}

export function useReportBuilder(source: ReportBuilderSource) {
    const { tt, getAllWeekDays, getAllShortWeekdayNames } = useI18n();

    const settingsStore = useSettingsStore();
    const userStore = useUserStore();
    const exchangeRatesStore = useExchangeRatesStore();
    const transactionCategoriesStore = useTransactionCategoriesStore();

    const query = ref<BuilderQuery>({ ...DEFAULT_BUILDER_QUERY });
    const fixedCategoryIds = ref<Set<string>>(new Set());
    const filtered = ref<{ key: string, totals: Map<string, DayTotals> } | null>(null);
    const failed = ref<boolean>(false);

    const expenseCategories = computed(() => transactionCategoriesStore.allTransactionCategories[CategoryType.Expense] ?? []);
    const categoryNodes = computed(() => expenseCategories.value.map(category => ({
        id: category.id,
        subCategoryIds: (category.subCategories ?? []).map(sub => sub.id)
    })));
    const categoryName = (id: string): string => transactionCategoriesStore.allTransactionCategoriesMap[id]?.name ?? '-';

    const categoryOptions = computed<{ id: string, name: string }[]>(() => [
        { id: '', name: tt('All spending') },
        ...expenseCategories.value
            .filter(category => !category.hidden || source.topCategoryIds.value.includes(category.id) || category.id === query.value.categoryId)
            .map(category => ({ id: category.id, name: category.name }))
    ]);

    const hasFixedBills = computed<boolean>(() => fixedCategoryIds.value.size > 0);
    const fixedCategoryNames = computed<string>(() => {
        const names = [ ...fixedCategoryIds.value ].map(id => {
            const category = transactionCategoriesStore.allTransactionCategoriesMap[id];
            const parent = category?.parentId ? transactionCategoriesStore.allTransactionCategoriesMap[category.parentId] : undefined;
            return category ? (parent ? `${parent.name} › ${category.name}` : category.name) : '';
        }).filter(name => !!name);
        return [ ...new Set(names) ].sort().join(', ');
    });

    const monthOptions = computed<{ value: BuilderMonths, name: string }[]>(() => [
        { value: 1, name: tt('This month') },
        { value: 3, name: tt('format.misc.lastMonthsOption', { count: 3 }) },
        { value: 6, name: tt('format.misc.lastMonthsOption', { count: 6 }) },
        { value: 12, name: tt('format.misc.lastMonthsOption', { count: 12 }) }
    ]);
    const viewOptions = computed<{ value: BuilderView, name: string }[]>(() => [
        { value: 'month', name: tt('By month') },
        { value: 'weekday', name: tt('By day of the week') },
        { value: 'total', name: tt('Total') }
    ]);

    const shortWeekdayNames = computed<string[]>(() => getAllShortWeekdayNames());
    const weekdayOptions = computed(() => getAllWeekDays(userStore.currentUserFirstDayOfWeek));
    const dayOptions = computed<{ value: number, name: string }[]>(() => weekdayOptions.value
        .map(day => ({ value: day.type, name: shortWeekdayNames.value[day.type] ?? day.displayName })));

    const readyQuestions = computed<(ReadyQuestion & { title: string, active: boolean })[]>(() => getReadyQuestions(source.topCategoryIds.value, hasFixedBills.value).map(question => {
        const category = categoryName(question.query.categoryId);
        const titles = {
            category: tt('format.misc.askCategory', { category }),
            weekday: tt('Which day do I spend the most?'),
            weekend: tt('format.misc.askWeekend', { category }),
            year: tt('format.misc.askYear', { category })
        };

        return { ...question, title: titles[question.kind], active: isSameQuery(question.query, query.value) };
    }));

    function isSameQuery(a: BuilderQuery, b: BuilderQuery): boolean {
        return a.categoryId === b.categoryId && a.months === b.months && a.view === b.view
            && a.withoutFixed === b.withoutFixed && a.weekdays.join() === b.weekdays.join();
    }

    const withoutFixed = computed<boolean>(() => query.value.withoutFixed && !query.value.categoryId && hasFixedBills.value);
    const excluded = computed<string>(() => getExcludedCategoryIds(categoryNodes.value,
        { categoryId: query.value.categoryId, withoutFixed: withoutFixed.value }, fixedCategoryIds.value).join(','));
    // the share of a total is measured against all spending, without the fixed bills when asked
    const baseExcluded = computed<string>(() => getExcludedCategoryIds(categoryNodes.value,
        { categoryId: '', withoutFixed: query.value.withoutFixed && hasFixedBills.value }, fixedCategoryIds.value).join(','));

    const cache = new Map<string, Map<string, DayTotals>>();
    let requestId = 0;
    let generation = 0;

    function loadTotals(excludedIds: string): Promise<Map<string, DayTotals>> {
        if (!excludedIds) {
            return Promise.resolve(source.dailyTotals.value);
        }

        const cached = cache.get(excludedIds);

        if (cached) {
            return Promise.resolve(cached);
        }

        const first = parseDateTimeFromKnownDateTimeFormat(source.minDate, KnownDateTimeFormat.DefaultDate);
        const loadedGeneration = generation;

        return services.getTransactionDailyAmounts({
            startTime: first ? first.getUnixTime() : 0,
            endTime: getTodayLastUnixTime(),
            useTransactionTimezone: settingsStore.appSettings.timezoneUsedForStatisticsInHomePage === TimezoneTypeForStatistics.TransactionTimezone.type,
            excludeCategoryIds: excludedIds.split(','),
            tagFilter: '',
            excludeThirdParty: true,
            ...source.getScopeAmountsFilter()
        }).then(response => {
            if (!response.data || !response.data.success || !response.data.result) {
                throw new Error('Unable to retrieve daily amounts');
            }

            const totals = getDailyTotals(response.data.result, userStore.currentUserDefaultCurrency,
                (amount, from, to) => exchangeRatesStore.getExchangedAmount(amount, from, to));

            if (loadedGeneration === generation) {
                cache.set(excludedIds, totals);
            }

            return totals;
        });
    }

    const base = ref<Map<string, DayTotals>>(new Map());

    function refresh(): void {
        const id = ++requestId;
        const key = `${excluded.value}|${baseExcluded.value}`;

        Promise.all([ loadTotals(excluded.value), loadTotals(baseExcluded.value) ]).then(([ selected, all ]) => {
            if (id === requestId) {
                base.value = all;
                filtered.value = { key, totals: selected };
                failed.value = false;
            }
        }).catch(error => {
            logger.error('failed to load the report builder data', error);

            if (id === requestId) {
                failed.value = true;
            }
        });
    }

    watch(source.dailyTotals, () => {
        // new data from the server: what was fetched for other choices is stale
        generation++;
        cache.clear();
        refresh();
    });
    watch([ excluded, baseExcluded ], refresh);

    // the answer waits for the data of the current choice instead of showing the one of the previous choice
    const ready = computed<boolean>(() => !!filtered.value && filtered.value.key === `${excluded.value}|${baseExcluded.value}`);

    const result = computed(() => filtered.value ? buildReport(filtered.value.totals, base.value,
        { ...query.value, withoutFixed: withoutFixed.value }, source.today, getFirstEntryDate(source.dailyTotals.value)) : null);

    const empty = computed<boolean>(() => !!result.value && result.value.total.isZero());
    const canWiden = computed<boolean>(() => query.value.months !== 12 || query.value.weekdays.length > 0);

    const subject = computed<string>(() => {
        if (query.value.categoryId) {
            return tt('format.misc.subjectCategory', { category: categoryName(query.value.categoryId) });
        }

        return withoutFixed.value ? tt('outside the fixed bills') : tt('in total');
    });

    function capitalize(text: string): string {
        return text.charAt(0).toLocaleUpperCase() + text.slice(1);
    }

    const answer = computed<string>(() => {
        const data = result.value;

        if (!data) {
            return '';
        }

        const days = query.value.weekdays.length
            ? ` (${dayOptions.value.filter(day => query.value.weekdays.includes(day.value)).map(day => day.name).join(', ')})`
            : '';
        const period = query.value.months === 1 ? tt('in this month') : tt('format.misc.inLastMonths', { count: query.value.months });
        const values = { subject: subject.value + days, period };

        if (data.total.isZero()) {
            return tt('format.misc.builderNothing', values);
        }

        if (query.value.view === 'weekday') {
            const top = data.topWeekday;

            if (!top) {
                return tt('The only spending here is from today, which is not over yet.');
            }

            const weekday = weekdayOptions.value.find(day => day.type === top.weekday)?.displayName ?? '';
            const sentence = { weekday, amount: source.formatAmount(top.average), subject: subject.value };

            return data.weekdays.length > 1
                ? tt('format.misc.builderTopWeekday', sentence)
                : capitalize(tt('format.misc.builderOneWeekday', sentence));
        }

        const spent = tt('format.misc.builderSpent', { ...values, amount: source.formatAmount(data.total) });

        return query.value.view === 'month' && data.closedMonthsAverage
            ? `${spent} ${tt('format.misc.builderClosedAverage', { amount: source.formatAmount(data.closedMonthsAverage) })}`
            : spent;
    });

    const bars = computed<BuilderBar[]>(() => {
        const data = result.value;

        if (!data || query.value.view === 'total') {
            return [];
        }

        const items = query.value.view === 'month'
            ? data.months.map(month => ({ key: month.month, label: source.formatMonth(month.month) + (month.running ? ' *' : ''), amount: month.total, highlight: false }))
            : data.weekdays
                .slice()
                .sort((a, b) => weekdayOptions.value.findIndex(day => day.type === a.weekday) - weekdayOptions.value.findIndex(day => day.type === b.weekday))
                .map(item => ({ key: String(item.weekday), label: shortWeekdayNames.value[item.weekday] ?? '', amount: item.average, highlight: item.weekday === data.topWeekday?.weekday }));
        const max = Math.max(1, ...items.map(item => item.amount.toDoubleNumber()));

        return items.map(item => ({
            key: item.key,
            label: item.label,
            value: source.formatAmount(item.amount),
            percent: Math.max(0, item.amount.toDoubleNumber()) / max * 100,
            highlight: item.highlight
        }));
    });

    const totalDetail = computed<string>(() => {
        const data = result.value;

        if (!data) {
            return '';
        }

        const days = tt('format.misc.daysWithSpending', { count: data.daysWithSpending });

        if (data.sharePercent === null) {
            return days;
        }

        const share = tt(query.value.withoutFixed && hasFixedBills.value ? 'format.misc.shareWithoutFixed' : 'format.misc.shareOfAll', { percent: data.sharePercent });
        return `${share} ${days}`;
    });

    const warnings = computed<string[]>(() => {
        const data = result.value;

        if (!data || empty.value) {
            return [];
        }

        const list: string[] = [];

        if (data.daysWithSpending < LOW_DATA_DAYS) {
            list.push(tt('format.misc.builderLowData', { count: data.daysWithSpending }));
        }

        if (query.value.view === 'weekday' && query.value.months === 1) {
            list.push(tt('One month has only about 4 of each day of the week: one large expense changes everything.'));
        }

        if (query.value.view === 'weekday' && !query.value.categoryId && !query.value.withoutFixed && hasFixedBills.value) {
            list.push(tt('Fixed bills fall on set dates and can inflate one day of the week. Turn on "Without fixed bills".'));
        }

        return list;
    });

    const notes = computed<string[]>(() => {
        const data = result.value;

        if (!data || empty.value) {
            return [];
        }

        const list: string[] = [];

        if (query.value.view === 'month') {
            list.push(tt('format.misc.builderRunningMonth', { month: source.formatMonth(source.today.substring(0, 7)), date: source.formatDate(source.today) }));
        } else if (query.value.view === 'weekday') {
            list.push(tt('Average per day (days without spending count as zero; today is left out).'));
        }

        if (data.incomplete) {
            list.push(tt('Some amounts are left out because there is no exchange rate for their currency.'));
        }

        return list;
    });

    function update(change: Partial<BuilderQuery>): void {
        query.value = { ...query.value, ...change };
    }

    /** A category picked elsewhere on the page. */
    function selectCategory(categoryId: string): void {
        query.value = { ...DEFAULT_BUILDER_QUERY, categoryId, months: 6 };
    }

    function loadFixedBills(): Promise<void> {
        // optional: without the fixed bills there is only one filter less
        return services.getAllRecurringBills().then(response => {
            const bills = response.data && response.data.success && response.data.result ? response.data.result : [];
            fixedCategoryIds.value = new Set(bills.map(bill => bill.categoryId).filter(id => !!id && id !== '0'));
        }).catch(error => {
            logger.warn('failed to load the fixed bills', error);
            fixedCategoryIds.value = new Set();
        });
    }

    loadFixedBills();

    return {
        query,
        categoryOptions,
        monthOptions,
        dayOptions,
        viewOptions,
        readyQuestions,
        hasFixedBills,
        fixedCategoryNames,
        ready,
        failed,
        result,
        empty,
        canWiden,
        answer,
        bars,
        totalDetail,
        warnings,
        notes,
        update,
        selectCategory,
        toggleDay: (weekday: number) => update({ weekdays: toggleWeekday(query.value.weekdays, weekday) }),
        widen: () => update({ months: 12, weekdays: [] }),
        retry: refresh,
        formatTotal: () => result.value ? source.formatAmount(result.value.total) : ''
    };
}

export type ReportBuilder = ReturnType<typeof useReportBuilder>;
