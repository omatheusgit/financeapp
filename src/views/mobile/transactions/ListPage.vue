<template>
    <f7-page ref="page" class="movements-page" ptr
             infinite
             :infinite-preloader="loadingMore"
             :infinite-distance="600"
             :with-subnavbar="showSearchbar"
             @ptr:refresh="reload"
             @page:afterin="onPageAfterIn"
             @infinite="loadMore(true)">
        <f7-navbar>
            <f7-nav-left :class="{ 'disabled': loading }" :back-link="tt('Back')" v-if="canGoBack"></f7-nav-left>
            <f7-nav-title :title="tt('Movements')" v-if="canGoBack"></f7-nav-title>
            <f7-nav-left class="destination-title" v-else>{{ tt('Movements') }}</f7-nav-left>
            <f7-nav-right :class="{ 'disabled': loading }">
                <screen-help path="/transaction/list" :page-type="String(pageType)" />
                <f7-link icon-f7="search" :aria-label="tt('Search')" @click="toggleSearchbar"></f7-link>
            </f7-nav-right>

            <f7-subnavbar :inner="false" v-if="showSearchbar">
                <f7-searchbar
                    custom-searchs
                    :value="query.keyword"
                    :placeholder="tt('Search transaction description')"
                    :disable-button-text="tt('Cancel')"
                    @change="changeKeywordFilter($event.target.value)"
                    @click:clear="changeKeywordFilter(''); showSearchbar = false"
                    @searchbar:disable="changeKeywordFilter(''); showSearchbar = false"
                ></f7-searchbar>
            </f7-subnavbar>
        </f7-navbar>

        <section-tabs current="/transaction/list" :page-type="String(pageType)" @select="changePageType" />

        <template #fixed>
            <main-tab-bar active="movements" />
        </template>

        <div class="filter-row" :class="{ 'disabled': loading }">
            <div class="filter-period">
                <f7-link :class="{ 'disabled': query.dateType === DateRange.All.type }" icon-f7="chevron_left" :aria-label="tt('Previous Period')" @click="shiftDateRange(query.minTime, query.maxTime, -1)"></f7-link>
                <f7-link class="filter-period-name" popover-open=".date-popover-menu">{{ periodName }}</f7-link>
                <f7-link :class="{ 'disabled': query.dateType === DateRange.All.type }" icon-f7="chevron_right" :aria-label="tt('Next Period')" @click="shiftDateRange(query.minTime, query.maxTime, 1)"></f7-link>
            </div>
            <f7-link data-tour="filters" class="filter-button" :class="{ 'filter-button-active': activeFilterCount }" @click="showFilterSheet = true">
                <f7-icon f7="line_horizontal_3_decrease" aria-hidden="true"></f7-icon>
                <span>{{ activeFilterCount ? `${tt('Filters')} ${activeFilterCount}` : tt('Filters') }}</span>
            </f7-link>
        </div>

        <div class="month-summary" v-if="monthSummary">
            <div class="month-summary-item">
                <span>{{ tt('Money in') }}</span>
                <strong class="text-income">{{ monthSummary.income }}</strong>
            </div>
            <div class="month-summary-item">
                <span>{{ tt('Money out') }}</span>
                <strong class="text-expense">{{ monthSummary.expense }}</strong>
            </div>
            <div class="month-summary-item">
                <span>{{ tt('Left over') }}</span>
                <strong>{{ monthSummary.leftOver }}</strong>
            </div>
        </div>

        <f7-block class="transaction-calendar-container" :class="{ 'margin-vertical': showSearchbar, 'margin-vertical-half': !showSearchbar }"
                  v-if="pageType === TransactionListPageType.Calendar.type">
            <transaction-calendar show-amount show-income-amount show-expense-amount show-alternate-date
                                  dates-have-any-transaction-clickable
                                  calendar-class="justify-content-center" week-day-name-type="short"
                                  :readonly="loading" :is-dark-mode="isDarkMode"
                                  :default-currency="false"
                                  :min-date="transactionCalendarMinDate"
                                  :max-date="transactionCalendarMaxDate"
                                  :daily-total-amounts="getDailyTotalAmounts(currentMonthTransactionData)"
                                  v-model="currentCalendarDate"></transaction-calendar>
        </f7-block>

        <f7-list strong inset dividers media-list class="skeleton-text transaction-info-list" v-if="loading">
            <f7-list-item class="transaction-info" title="Category name" subtitle="Account name" after="0.00 USD"
                          :key="itemIdx" v-for="itemIdx in [ 1, 2, 3, 4, 5, 6 ]">
                <template #media>
                    <f7-icon f7="app_fill"></f7-icon>
                </template>
            </f7-list-item>
        </f7-list>

        <f7-list strong inset dividers :class="{ 'margin-vertical': pageType === TransactionListPageType.Calendar.type || showSearchbar, 'margin-vertical-half': pageType !== TransactionListPageType.Calendar.type && !showSearchbar }"
                 v-if="!loading && noTransaction">
            <f7-list-item :title="tt('No transaction data')"></f7-list-item>
        </f7-list>

        <f7-block class="combination-list-wrapper"
                  :class="{ 'margin-vertical': index > 0 || pageType === TransactionListPageType.Calendar.type || showSearchbar, 'margin-vertical-half': index === 0 && pageType !== TransactionListPageType.Calendar.type && !showSearchbar, 'no-accordion-toggle': pageType !== TransactionListPageType.List.type && pageType !== TransactionListPageType.Gallery.type, 'movements-first-month': index === 0 }"
                  :key="transactionMonthList.yearDashMonth" v-for="(transactionMonthList, index) in transactions">
            <f7-accordion-item :opened="transactionMonthList.opened"
                               @accordion:open="collapseTransactionMonthList(transactionMonthList, false)"
                               @accordion:opened="onTransactionMonthListCollapseStateChanged"
                               @accordion:close="collapseTransactionMonthList(transactionMonthList, true)"
                               @accordion:closed="onTransactionMonthListCollapseStateChanged">
                <f7-block-title :id="getTransactionMonthTitleDomId(transactionMonthList.yearDashMonth)" v-if="!queryMonthlyData && (pageType === TransactionListPageType.List.type || pageType === TransactionListPageType.Gallery.type)">
                    <f7-accordion-toggle>
                        <f7-list strong inset dividers media-list
                                 class="transaction-amount-list combination-list-header"
                                 :class="transactionMonthList.opened ? 'combination-list-opened' : 'combination-list-closed'">
                            <f7-list-item>
                                <template #title>
                                    <small>
                                        <span>{{ getDisplayLongYearMonth(transactionMonthList) }}</span>
                                    </small>
                                    <small class="transaction-amount-statistics" v-if="showTotalAmountInTransactionListPage && hasMonthTotalAmount(transactionMonthList)">
                                        <span class="text-income">
                                            {{ getDisplayMonthTotalAmount(transactionMonthList, '+')?.income }}
                                        </span>
                                        <span class="text-expense">
                                            {{ getDisplayMonthTotalAmount(transactionMonthList, '-')?.expense }}
                                        </span>
                                    </small>
                                    <f7-icon class="combination-list-chevron-icon" :f7="transactionMonthList.opened ? 'chevron_up' : 'chevron_down'"></f7-icon>
                                </template>
                            </f7-list-item>
                        </f7-list>
                    </f7-accordion-toggle>
                </f7-block-title>
                <f7-accordion-content>
                    <f7-block :style="{ height: getTransactionMonthListHeight(transactionMonthList) }"
                              v-if="isTransactionMonthListInvisible(transactionMonthList)" />
                    <div class="transaction-month-list"
                         :id="getTransactionMonthListDomId(transactionMonthList.yearDashMonth)"
                         v-if="!isTransactionMonthListInvisible(transactionMonthList) && (pageType === TransactionListPageType.List.type || pageType === TransactionListPageType.Calendar.type)">
                        <template :key="group.key" v-for="group in getDayGroups(transactionMonthList)">
                            <div class="transaction-day-header">
                                <span>{{ group.title }}</span>
                                <span v-if="group.total">{{ group.total }}</span>
                            </div>
                            <f7-list strong inset dividers media-list accordion-list class="transaction-info-list transaction-day-card">
                                <f7-list-item swipeout accordion-item no-chevron
                                              class="transaction-info"
                                              :class="{ 'transaction-saved': savedRowIds.has(transaction.id) }"
                                              :id="getTransactionDomId(transaction)"
                                              :link="`/transaction/detail?id=${transaction.id}&type=${transaction.type}`"
                                              :key="transaction.id"
                                              v-for="transaction in group.items">
                                    <template #media>
                                        <div class="transaction-icon display-flex align-items-center ebk-tone-badge"
                                             :class="`ebk-tone--${getTransactionTone(transaction.category?.type, transaction.type)}`">
                                            <ItemIcon :icon-type="getCategoryIconType(transaction.category.iconType)"
                                                      :icon-id="transaction.category.icon"
                                                      :color="transaction.category.color"
                                                      v-if="transaction.category && transaction.category.color"></ItemIcon>
                                            <f7-icon v-else f7="pencil_ellipsis_rectangle"></f7-icon>
                                        </div>
                                    </template>
                                    <template #title>
                                        <span class="transaction-category-name">{{ getRowName(transaction) }}</span>
                                    </template>
                                    <template #after>
                                        <div class="transaction-amount" v-if="transaction.sourceAccount"
                                             :class="{ 'text-expense': transaction.type === TransactionType.Expense, 'text-income': transaction.type === TransactionType.Income }">
                                            <span>{{ getDisplayAmount(transaction) }}</span>
                                        </div>
                                    </template>
                                    <template #subtitle>
                                        <f7-icon class="transaction-picture-indicator" f7="photo" size="14"
                                                 :aria-label="tt('Transaction Pictures')" role="img"
                                                 v-if="showPictureIndicatorInTransactionListPage && transaction.pictures?.length"/>
                                        <span>{{ getRowDetail(transaction) }}</span>
                                    </template>
                                    <template #footer>
                                        <div class="transaction-tags" v-if="showTagInTransactionListPage && transaction.tagIds && transaction.tagIds.length">
                                                <f7-chip media-text-color="var(--f7-chip-text-color)" class="transaction-tag"
                                                         :text="allTransactionTags[tagId]?.name"
                                                         :key="tagId"
                                                         v-for="tagId in transaction.tagIds">
                                                    <template #media>
                                                        <f7-icon f7="number"></f7-icon>
                                                    </template>
                                                </f7-chip>
                                            </div>
                                    </template>
                            <f7-swipeout-actions :left="textDirection === TextDirection.RTL"
                                                 :right="textDirection === TextDirection.LTR">
                                <f7-swipeout-button color="primary" close
                                                    :text="tt('Duplicate')"
                                                    v-if="transaction.type !== TransactionType.ModifyBalance"
                                                    @click="duplicate(transaction)"></f7-swipeout-button>
                                <f7-swipeout-button class="swipe-edit" close
                                                    :text="tt('Edit')"
                                                    v-if="transaction.editable"
                                                    @click="edit(transaction)"></f7-swipeout-button>
                                <f7-swipeout-button color="red" class="padding-horizontal"
                                                    :aria-label="tt('Delete')"
                                                    v-if="transaction.editable"
                                                    @click="remove(transaction, false)">
                                    <f7-icon f7="trash"></f7-icon>
                                </f7-swipeout-button>
                            </f7-swipeout-actions>
                                </f7-list-item>
                            </f7-list>
                        </template>
                    </div>
                    <f7-list strong inset dividers media-list accordion-list
                             class="transaction-info-list transaction-month-list combination-list-content transaction-gallery-list"
                             :id="getTransactionMonthListDomId(transactionMonthList.yearDashMonth)"
                             v-if="!isTransactionMonthListInvisible(transactionMonthList) && (pageType === TransactionListPageType.Gallery.type)">
                        <f7-list-item class="transaction-gallery-container">
                            <template #default>
                                <div class="transaction-gallery-grid">
                                    <div class="transaction-picture-cell" :key="pictureInfo.pictureId"
                                         v-for="[transaction, pictureInfo] in allTransactionPictures(transactionMonthList.items)">
                                        <image-box class="transaction-picture-img" alt="picture"
                                                   :link="`/transaction/detail?id=${transaction.id}&type=${transaction.type}`"
                                                   :src="getTransactionPictureUrl(pictureInfo)">
                                            <template #error>
                                                {{ tt('Failed to load image, please check whether the config "domain" and "root_url" are set correctly.') }}
                                            </template>
                                        </image-box>
                                    </div>
                                </div>
                            </template>
                        </f7-list-item>
                    </f7-list>
                </f7-accordion-content>
            </f7-accordion-item>
        </f7-block>

        <f7-block class="text-align-center" :class="{ 'disabled': loadingMore }" v-show="!loading && hasMoreTransaction"
                  v-if="pageType === TransactionListPageType.List.type || pageType === TransactionListPageType.Gallery.type">
            <f7-link href="#" @click="loadMore(false)">{{ tt('Load More') }}</f7-link>
        </f7-block>

        <f7-popover class="date-popover-menu" @popover:open="onPopoverOpen">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :title="dateRange.displayName"
                              :class="{ 'list-item-selected': query.dateType === dateRange.type }"
                              :key="dateRange.type"
                              v-for="dateRange in allDateRanges"
                              v-show="pageType === TransactionListPageType.List.type || pageType === TransactionListPageType.Gallery.type || dateRange.type === DateRange.ThisMonth.type || dateRange.type === DateRange.LastMonth.type || dateRange.type === DateRange.Custom.type"
                              @click="changeDateFilter(dateRange.type)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.dateType === dateRange.type"></f7-icon>
                    </template>
                    <template #footer>
                        <div v-if="dateRange.isUserCustomRange && query.dateType === dateRange.type && query.minTime && query.maxTime">
                            <span>{{ queryMinTime }}</span>
                            <span>&nbsp;-&nbsp;</span>
                            <br/>
                            <span>{{ queryMaxTime }}</span>
                        </div>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <date-range-selection-sheet :title="tt('Custom Date Range')"
                                    :min-time="customMinDatetime"
                                    :max-time="customMaxDatetime"
                                    v-model:show="showCustomDateRangeSheet"
                                    @dateRange:change="changeCustomDateFilter">
        </date-range-selection-sheet>

        <month-selection-sheet :title="tt('Select Month')"
                               :model-value="queryMonth"
                               v-model:show="showCustomMonthSheet"
                               @update:modelValue="changeCustomMonthDateFilter">
        </month-selection-sheet>

        <f7-popover class="category-popover-menu" @popover:open="onCategoryPopoverOpen">
            <f7-list dividers accordion-list>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': !query.categoryIds }"
                              :title="tt('All')"
                              @click="changeCategoryFilter('')">
                    <template #media>
                        <f7-icon f7="rectangle_grid_2x2"></f7-icon>
                    </template>
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="!query.categoryIds"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.categoryIds && queryAllFilterCategoryIdsCount > 1 }"
                              :title="tt('Multiple Categories')"
                              @click="filterMultipleCategories()"
                              v-if="allAvailableCategoriesCount > 0">
                    <template #media>
                        <f7-icon f7="rectangle_on_rectangle"></f7-icon>
                    </template>
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.categoryIds && queryAllFilterCategoryIdsCount > 1"></f7-icon>
                    </template>
                </f7-list-item>
                <template :key="categoryType"
                          v-for="(categories, categoryType) in allPrimaryCategories">
                    <template v-if="categories && categories.length">
                        <f7-list-item divider :title="getTransactionTypeName(categoryTypeToTransactionType(parseInt(categoryType)), 'Type')"></f7-list-item>
                        <f7-list-item accordion-item
                                      :title="category.name"
                                      :class="getCategoryListItemCheckedClass(category, queryAllFilterCategoryIds)"
                                      :key="category.id"
                                      v-for="category in categories"
                                      v-show="!category.hidden || queryAllFilterCategoryIds[category.id] || allCategories[query.categoryIds]?.parentId === category.id || hasSubCategoryInQuery(category)"
                        >
                            <template #media>
                                <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getCategoryTone(category.type)}`">
                                    <ItemIcon :icon-type="getCategoryIconType(category.iconType)" :icon-id="category.icon" :color="category.color"></ItemIcon>
                                </span>
                            </template>
                            <f7-accordion-content>
                                <f7-list dividers class="padding-inline-start">
                                    <f7-list-item link="#" no-chevron popover-close
                                                  :class="{ 'list-item-selected': query.categoryIds === category.id, 'item-in-multiple-selection': queryAllFilterCategoryIdsCount > 1 && queryAllFilterCategoryIds[category.id] }"
                                                  :title="tt('All')" @click="changeCategoryFilter(category.id)">
                                        <template #media>
                                            <f7-icon f7="rectangle_grid_2x2"></f7-icon>
                                        </template>
                                        <template #after>
                                            <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.categoryIds === category.id"></f7-icon>
                                        </template>
                                    </f7-list-item>
                                    <f7-list-item link="#" no-chevron popover-close
                                                  :class="{ 'list-item-selected': query.categoryIds === subCategory.id, 'item-in-multiple-selection': queryAllFilterCategoryIdsCount > 1 && queryAllFilterCategoryIds[subCategory.id] }"
                                                  :title="subCategory.name"
                                                  :key="subCategory.id"
                                                  v-for="subCategory in category.subCategories"
                                                  v-show="!subCategory.hidden || queryAllFilterCategoryIds[subCategory.id]"
                                                  @click="changeCategoryFilter(subCategory.id)"
                                    >
                                        <template #media>
                                            <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getCategoryTone(subCategory.type)}`">
                                                <ItemIcon :icon-type="getCategoryIconType(subCategory.iconType)" :icon-id="subCategory.icon" :color="subCategory.color"></ItemIcon>
                                            </span>
                                        </template>
                                        <template #after>
                                            <f7-icon class="list-item-checked-icon"
                                                     f7="checkmark_alt"
                                                     v-if="query.categoryIds === subCategory.id">
                                            </f7-icon>
                                        </template>
                                    </f7-list-item>
                                </f7-list>
                            </f7-accordion-content>
                        </f7-list-item>
                    </template>
                </template>
            </f7-list>
        </f7-popover>

        <f7-popover class="account-popover-menu" @popover:open="onPopoverOpen">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': !query.accountIds }"
                              :title="tt('All')"
                              @click="changeAccountFilter('')">
                    <template #media>
                        <f7-icon f7="rectangle_grid_2x2"></f7-icon>
                    </template>
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="!query.accountIds"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.accountIds && queryAllFilterAccountIdsCount > 1 }"
                              :title="tt('Multiple Accounts')"
                              @click="filterMultipleAccounts()"
                              v-if="allAvailableAccountsCount > 0">
                    <template #media>
                        <f7-icon f7="rectangle_on_rectangle"></f7-icon>
                    </template>
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.accountIds && queryAllFilterAccountIdsCount > 1"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.accountIds === account.id, 'item-in-multiple-selection': queryAllFilterAccountIdsCount > 1 && queryAllFilterAccountIds[account.id] }"
                              :title="account.name"
                              :key="account.id"
                              v-for="account in allAccounts"
                              v-show="(!account.hidden && (!allAccountsMap[account.parentId] || !allAccountsMap[account.parentId]!.hidden)) || queryAllFilterAccountIds[account.id]"
                              @click="changeAccountFilter(account.id)"
                >
                    <template #media>
                        <span class="ebk-tone-badge ebk-tone-badge--xs" :class="`ebk-tone--${getAccountTone()}`">
                            <ItemIcon :icon-type="getAccountIconType(account.iconType)" :icon-id="account.icon" :color="account.color"></ItemIcon>
                        </span>
                    </template>
                    <template #after>
                        <f7-icon class="list-item-checked-icon"
                                 f7="checkmark_alt"
                                 v-if="query.accountIds === account.id">
                        </f7-icon>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <f7-sheet class="filter-sheet" swipe-to-close backdrop :opened="showFilterSheet" @sheet:closed="showFilterSheet = false">
            <f7-page-content>
                <div class="filter-sheet-header">
                    <strong>{{ tt('Filters') }}</strong>
                    <f7-link :class="{ 'disabled': !activeFilterCount }" @click="clearFilters">{{ tt('Clear') }}</f7-link>
                </div>
                <f7-list strong inset dividers class="margin-vertical-half">
                    <f7-list-item link="#" popover-open=".type-popover-menu" :title="tt('Type')" :after="typeFilterName"></f7-list-item>
                    <f7-list-item link="#" popover-open=".category-popover-menu" :class="{ 'disabled': query.type === 1 }" :title="tt('Category')" :after="query.categoryIds ? queryCategoryName : tt('All')"></f7-list-item>
                    <f7-list-item link="#" popover-open=".account-popover-menu" :title="tt('Account')" :after="query.accountIds ? queryAccountName : tt('All')"></f7-list-item>
                    <f7-list-item link="#" popover-open=".amount-popover-menu" :title="tt('Amount')" :after="query.amountFilter ? queryAmount : tt('All')"></f7-list-item>
                    <f7-list-item link="#" popover-open=".tag-popover-menu" :title="tt('Tags')" :after="query.tagFilter ? String(queryAllFilterTagIdsCount || tt('Without Tags')) : tt('All')"></f7-list-item>
                    <f7-list-item link="#" popover-open=".date-popover-menu" :title="tt('Period')" :after="periodName"></f7-list-item>
                </f7-list>
                <f7-block>
                    <f7-button large fill round sheet-close>{{ showResultsText }}</f7-button>
                </f7-block>
            </f7-page-content>
        </f7-sheet>

        <f7-popover class="type-popover-menu">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.type === 0 }"
                              :title="tt('All')"
                              @click="changeTypeFilter(0)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.type === 0"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.type === 1 }"
                              :title="tt('Modify Balance')"
                              @click="changeTypeFilter(1)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.type === 1"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.type === 2 }"
                              :title="tt('Income')"
                              @click="changeTypeFilter(2)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.type === 2"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.type === 3 }"
                              :title="tt('Expense')"
                              @click="changeTypeFilter(3)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.type === 3"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.type === 4 }"
                              :title="tt('Transfer')"
                              @click="changeTypeFilter(4)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.type === 4"></f7-icon>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <f7-popover class="amount-popover-menu">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': !query.amountFilter }"
                              :title="tt('All')"
                              @click="changeAmountFilter('')">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="!query.amountFilter"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :key="filterType.type"
                              :class="{ 'list-item-selected': query.amountFilter && query.amountFilter.startsWith(`${filterType.type}:`) }"
                              :title="tt(filterType.name)"
                              v-for="filterType in AmountFilterType.values()"
                              @click="changeAmountFilter(filterType.type)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.amountFilter && query.amountFilter.startsWith(`${filterType.type}:`)"></f7-icon>
                    </template>
                    <template #footer>
                        <span class="margin-inline-end-half" v-if="query.amountFilter && query.amountFilter.startsWith(`${filterType.type}:`)">{{ queryAmount }}</span>
                    </template>
                </f7-list-item>
            </f7-list>
        </f7-popover>

        <f7-popover class="tag-popover-menu">
            <f7-list dividers>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': !query.tagFilter }"
                              :title="tt('All')"
                              @click="changeTagFilter('')">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="!query.tagFilter"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.tagFilter === TransactionTagFilter.TransactionNoTagFilterValue }"
                              :title="tt('Without Tags')"
                              @click="changeTagFilter(TransactionTagFilter.TransactionNoTagFilterValue)">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.tagFilter === TransactionTagFilter.TransactionNoTagFilterValue"></f7-icon>
                    </template>
                </f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :class="{ 'list-item-selected': query.tagFilter && queryAllFilterTagIdsCount > 1 }"
                              :title="tt('Multiple Tags')" @click="filterMultipleTags()" v-if="allAvailableTagsCount > 0">
                    <template #after>
                        <f7-icon class="list-item-checked-icon" f7="checkmark_alt" v-if="query.tagFilter && queryAllFilterTagIdsCount > 1"></f7-icon>
                    </template>
                </f7-list-item>

                <template :key="transactionTagGroup.id"
                          v-for="transactionTagGroup in allTransactionTagGroupsWithDefault">
                    <f7-list-item group-title class="transaction-tag-group" v-if="allTransactionTagsByGroup[transactionTagGroup.id] && allTransactionTagsByGroup[transactionTagGroup.id]?.length && hasVisibleTagsInTagGroup(transactionTagGroup)">
                        <small>{{ transactionTagGroup.name }}</small>
                    </f7-list-item>

                    <f7-list-item link="#" no-chevron popover-close
                                  :title="transactionTag.name"
                                  :class="{ 'list-item-selected': queryAllFilterTagIdsCount === 1 && isDefined(queryAllFilterTagIds[transactionTag.id]), 'item-in-multiple-selection': queryAllFilterTagIdsCount > 1 && isDefined(queryAllFilterTagIds[transactionTag.id]) }"
                                  :key="transactionTag.id"
                                  v-for="transactionTag in (allTransactionTagsByGroup[transactionTagGroup.id] ?? [])"
                                  v-show="!transactionTag.hidden || isDefined(queryAllFilterTagIds[transactionTag.id])"
                                  @click="changeTagFilter(TransactionTagFilter.of(transactionTag.id).toTextualTagFilter())"
                    >
                        <template #before-title>
                            <f7-icon class="transaction-tag-name transaction-tag-icon" f7="number"></f7-icon>
                        </template>
                        <template #after>
                            <f7-icon class="list-item-checked-icon"
                                     :f7="queryAllFilterTagIds[transactionTag.id] === true ? 'checkmark_alt' : (queryAllFilterTagIds[transactionTag.id] === false ? 'multiply' : undefined)"
                                     v-if="isDefined(queryAllFilterTagIds[transactionTag.id])">
                            </f7-icon>
                        </template>
                    </f7-list-item>
                </template>
            </f7-list>
        </f7-popover>

        <f7-actions close-by-outside-click close-on-escape :opened="showDeleteActionSheet" @actions:closed="showDeleteActionSheet = false">
            <f7-actions-group>
                <f7-actions-label>{{ tt('Are you sure you want to delete this transaction?') }}</f7-actions-label>
                <f7-actions-button color="red" @click="remove(transactionToDelete, true)">{{ tt('Delete') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import MainTabBar from '@/components/mobile/MainTabBar.vue';
import SectionTabs from '@/components/mobile/SectionTabs.vue';
import { getAccountTone, getCategoryTone, getTransactionTone } from '@/lib/tone.ts';
import { takeSavedRows } from '@/lib/fresh_rows.ts';
import { ref, computed, useTemplateRef, watch, nextTick, onMounted, onUnmounted } from 'vue';
import type { Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { scrollToSelectedItem } from '@/lib/ui/common.ts';
import {
    type Framework7Dom,
    useI18nUIComponents,
    showLoading,
    hideLoading,
    onSwipeoutDeleted,
    getElementActualHeights,
    getElementBoundingRect,
    onInfiniteScrolling
} from '@/lib/ui/mobile.ts';
import { TransactionListPageType, useTransactionListPageBase } from '@/views/base/transactions/TransactionListPageBase.ts';

import { useEnvironmentsStore } from '@/stores/environment.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';
import { type TransactionMonthList, useTransactionsStore } from '@/stores/transaction.ts';

import { keys } from '@/core/base.ts';
import { TextDirection } from '@/core/text.ts';
import {
    type TextualYearMonth,
    type Year0BasedMonth,
    type TimeRangeAndDateType,
    DateRangeScene,
    DateRange
} from '@/core/datetime.ts';
import { AmountFilterType } from '@/core/numeral.ts';
import { TransactionType } from '@/core/transaction.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';
import { type Transaction, TransactionTagFilter } from '@/models/transaction.ts';

import {
    isDefined,
    isNumber
} from '@/lib/common.ts';
import { BIG_DECIMAL_ZERO } from '@/lib/numeral.ts';
import {
    getCurrentUnixTime,
    parseDateTimeFromUnixTime,
    parseDateTimeFromUnixTimeWithTimezoneOffset,
    getDayFirstDateTimeBySpecifiedUnixTime,
    getYearMonthFirstUnixTime,
    getYearMonthLastUnixTime,
    getShiftedDateRangeAndDateType,
    getShiftedDateRangeAndDateTypeForBillingCycle,
    getDateTypeByDateRange,
    getDateTypeByBillingCycleDateRange,
    getDateRangeByDateType,
    getDateRangeByBillingCycleDateType,
    getDateRangeByLastReconciledTimeRangeDateType,
    getFullMonthDateRange,
    getValidMonthDayOrCurrentDayShortDate
} from '@/lib/datetime.ts';
import {
    getAccountIconType,
    getCategoryIconType
} from '@/lib/icon.ts';
import {
    categoryTypeToTransactionType,
    transactionTypeToCategoryType
} from '@/lib/category.ts';
import { allTransactionPictures } from '@/lib/transaction.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
}>();

const {
    tt,
    getCurrentLanguageTextDirection,
    getAllLongMonthNames,
    getWeekdayLongName,
    formatAmountToLocalizedNumeralsWithCurrency
} = useI18n();

const { showAlert, showToast, routeBackOnError } = useI18nUIComponents();

const {
    pageType,
    loading,
    customMinDatetime,
    customMaxDatetime,
    currentCalendarDate,
    firstDayOfWeek,
    fiscalYearStart,
    selectedAccountDefaultCurrency,
    showTotalAmountInTransactionListPage,
    showTagInTransactionListPage,
    showPictureIndicatorInTransactionListPage,
    allDateRanges,
    allAccounts,
    allAccountsMap,
    allAvailableAccountsCount,
    allCategories,
    allPrimaryCategories,
    allAvailableCategoriesCount,
    allTransactionTagGroupsWithDefault,
    allTransactionTagsByGroup,
    allTransactionTags,
    allAvailableTagsCount,
    query,
    queryDateRangeName,
    queryMinTime,
    queryMaxTime,
    queryMonthlyData,
    queryMonth,
    queryAllFilterCategoryIds,
    queryAllFilterAccountIds,
    queryAllFilterTagIds,
    queryAllFilterCategoryIdsCount,
    queryAllFilterAccountIdsCount,
    queryAllFilterTagIdsCount,
    queryAccountName,
    queryCategoryName,
    queryAmount,
    transactionCalendarMinDate,
    transactionCalendarMaxDate,
    currentMonthTransactionData,
    hasSubCategoryInQuery,
    hasVisibleTagsInTagGroup,
    hasMonthTotalAmount,
    getDailyTotalAmounts,
    getDisplayMonthTotalAmount,
    getDisplayLongYearMonth,
    getDisplayAmount,
    getTransactionTypeName,
    getTransactionPictureUrl
} = useTransactionListPageBase();

const environmentsStore = useEnvironmentsStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTagsStore = useTransactionTagsStore();
const transactionsStore = useTransactionsStore();

const loadingError = ref<unknown | null>(null);
const loadingMore = ref<boolean>(false);
const transactionToDelete = ref<Transaction | null>(null);
const transactionInvisibleYearMonths = ref<Record<TextualYearMonth, boolean>>({});
const transactionYearMonthListHeights = ref<Record<TextualYearMonth, number>>({});
const showSearchbar = ref<boolean>(false);
const showCustomDateRangeSheet = ref<boolean>(false);
const showCustomMonthSheet = ref<boolean>(false);
const showDeleteActionSheet = ref<boolean>(false);
const showFilterSheet = ref<boolean>(false);

// Opened from a widget or an account: there is a screen to go back to. From the bottom bar there is none.
const canGoBack = !props.f7route.query['root'];

const textDirection = computed<TextDirection>(() => getCurrentLanguageTextDirection());
const isDarkMode = computed<boolean>(() => environmentsStore.framework7DarkMode || false);

const transactions = computed<TransactionMonthList[]>(() => {
    if (loading.value) {
        return [];
    }

    if (pageType.value === TransactionListPageType.List.type || pageType.value === TransactionListPageType.Gallery.type) {
        return transactionsStore.transactions;
    } else if (pageType.value === TransactionListPageType.Calendar.type) {
        if (queryMonthlyData.value) {
            const transactionData = currentMonthTransactionData.value;

            if (!transactionData || !transactionData.items) {
                return [];
            }

            const transactions :Transaction[] = [];

            for (const transaction of transactionData.items) {
                if (transaction.gregorianCalendarYearDashMonthDashDay === currentCalendarDate.value) {
                    transactions.push(transaction);
                }
            }

            const dailyTransactionList: TransactionMonthList = {
                year: currentMonthTransactionData.value.year,
                month: currentMonthTransactionData.value.month,
                yearDashMonth: currentMonthTransactionData.value.yearDashMonth,
                opened: true,
                items: transactions,
                inflowOutflowTotalAmount: {
                    transactionCount: transactions.length,
                    income: BIG_DECIMAL_ZERO,
                    expense: BIG_DECIMAL_ZERO,
                    incompleteIncome: false,
                    incompleteExpense: false
                },
                inflowOutflowDailyTotalAmounts: {},
                incomeExpenseTotalAmount: {
                    transactionCount: transactions.length,
                    income: BIG_DECIMAL_ZERO,
                    expense: BIG_DECIMAL_ZERO,
                    incompleteIncome: false,
                    incompleteExpense: false
                },
                incomeExpenseDailyTotalAmounts: {}
            };

            return [dailyTransactionList];
        } else {
            return [];
        }
    } else {
        return [];
    }
});

const noTransaction = computed<boolean>(() => {
    if (pageType.value === TransactionListPageType.List.type || pageType.value === TransactionListPageType.Gallery.type) {
        return transactionsStore.noTransaction;
    } else if (pageType.value === TransactionListPageType.Calendar.type) {
        return !transactions.value || !transactions.value.length || !transactions.value[0]!.items || !transactions.value[0]!.items.length;
    } else {
        return true;
    }
});

const hasMoreTransaction = computed<boolean>(() => transactionsStore.hasMoreTransaction);

interface DayGroup {
    key: string;
    title: string;
    total: string;
    items: Transaction[];
}

// "Dezembro", with the year only when it is not the current one. Longer periods keep their own name.
const periodName = computed<string>(() => {
    if (query.value.dateType === DateRange.All.type) {
        return tt('All');
    }

    if (!queryMonthlyData.value) {
        return queryDateRangeName.value;
    }

    const date = parseDateTimeFromUnixTime(query.value.minTime);
    const month = getAllLongMonthNames()[date.getGregorianCalendarMonth() - 1] ?? '';
    const year = date.getGregorianCalendarYear();

    return year === new Date().getFullYear() ? month : `${month} ${year}`;
});

const activeFilterCount = computed<number>(() => [query.value.type, query.value.categoryIds, query.value.accountIds, query.value.amountFilter, query.value.tagFilter].filter(value => !!value).length);

const typeFilterName = computed<string>(() => tt(['All', 'Modify Balance', 'Income', 'Expense', 'Transfer'][query.value.type] ?? 'All'));

const showResultsText = computed<string>(() => {
    const count = queryMonthlyData.value ? (noTransaction.value ? 0 : currentMonthTransactionData.value?.items.length) : undefined;
    return count === undefined || loading.value ? tt('Show results') : tt('format.misc.showCountResults', { count });
});

const monthSummary = computed<{ income: string, expense: string, leftOver: string } | null>(() => {
    const data = currentMonthTransactionData.value;

    if (loading.value || !queryMonthlyData.value || !showTotalAmountInTransactionListPage.value || pageType.value === TransactionListPageType.Gallery.type || !data?.incomeExpenseTotalAmount) {
        return null;
    }

    const { income, expense } = data.incomeExpenseTotalAmount;
    const format = (value: typeof income): string => formatAmountToLocalizedNumeralsWithCurrency(value, selectedAccountDefaultCurrency.value);

    return { income: format(income), expense: format(expense), leftOver: format(income.subtract(expense)) };
});

function getDayTitle(transaction: Transaction): string {
    const day = transaction.gregorianCalendarDayOfMonth ?? 0;
    const date = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.time, transaction.utcOffset);
    const month = getAllLongMonthNames()[date.getGregorianCalendarMonth() - 1] ?? '';
    const today = new Date();
    const daysAgo = Math.round((new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime()
        - new Date(date.getGregorianCalendarYear(), date.getGregorianCalendarMonth() - 1, day).getTime()) / 86400000);
    let name = '';

    if (daysAgo === 0) {
        name = tt('Today');
    } else if (daysAgo === 1) {
        name = tt('Yesterday');
    } else if (transaction.displayDayOfWeek) {
        name = getWeekdayLongName(transaction.displayDayOfWeek).replace(/-feira$/, '');
        name = name.charAt(0).toLocaleUpperCase() + name.slice(1);
    }

    return tt('format.misc.dayOfMonthTitle', { name, day, month: month.toLocaleLowerCase() });
}

function getDayGroups(monthList: TransactionMonthList): DayGroup[] {
    const groups: DayGroup[] = [];

    for (const transaction of monthList.items) {
        const key = `${monthList.yearDashMonth}-${transaction.gregorianCalendarDayOfMonth}`;
        let group = groups[groups.length - 1];

        if (!group || group.key !== key) {
            const expense = monthList.incomeExpenseDailyTotalAmounts?.[`${transaction.gregorianCalendarDayOfMonth}`]?.expense;

            group = {
                key: key,
                title: getDayTitle(transaction),
                total: showTotalAmountInTransactionListPage.value && expense && !expense.isZero() ? formatAmountToLocalizedNumeralsWithCurrency(expense, selectedAccountDefaultCurrency.value) : '',
                items: []
            };
            groups.push(group);
        }

        group.items.push(transaction);
    }

    return groups;
}

function getRowName(transaction: Transaction): string {
    if (transaction.type === TransactionType.ModifyBalance) {
        return tt('Modify Balance');
    }

    return transaction.category?.name ?? getTransactionTypeName(transaction.type, 'Transaction');
}

// The description, when it says more than the name, and the account.
function getRowDetail(transaction: Transaction): string {
    const parts: string[] = [];

    if (transaction.comment && transaction.comment !== getRowName(transaction)) {
        parts.push(transaction.comment);
    }

    const source = transaction.sourceAccount;
    const destination = transaction.destinationAccount;

    if (source && transaction.type === TransactionType.Transfer && destination && destination.id !== source.id) {
        parts.push(tt('format.misc.transferFromTo', { from: source.name, to: destination.name }));
    } else if (source) {
        parts.push(source.name);
    }

    return parts.join(' · ');
}

function clearFilters(): void {
    const changed = transactionsStore.updateTransactionListFilter({
        type: 0,
        categoryIds: '',
        accountIds: '',
        amountFilter: '',
        tagFilter: ''
    });

    if (changed) {
        reload();
    }
}

function getTransactionMonthTitleDomId(yearMonth: TextualYearMonth): string {
    return 'transaction_month_title_' + yearMonth;
}

function getTransactionMonthListDomId(yearMonth: TextualYearMonth): string {
    return 'transaction_month_list_' + yearMonth;
}

function getTransactionDomId(transaction: Transaction): string {
    return 'transaction_' + transaction.id;
}

function isTransactionMonthListInvisible(transactionMonthList: TransactionMonthList): boolean {
    if (!transactionYearMonthListHeights.value[transactionMonthList.yearDashMonth]) {
        return false;
    }

    if (!transactionMonthList.opened) {
        return true;
    }

    if (transactionInvisibleYearMonths.value[transactionMonthList.yearDashMonth]) {
        return true;
    }

    return false;
}

function getTransactionMonthListHeight(transactionMonthList: TransactionMonthList): string {
    if (isTransactionMonthListInvisible(transactionMonthList)) {
        return transactionYearMonthListHeights.value[transactionMonthList.yearDashMonth] + 'px';
    }

    return 'auto';
}

function setTransactionMonthListHeights(reset: boolean): Promise<unknown> {
    return nextTick(() => {
        if (reset) {
            transactionInvisibleYearMonths.value = {};
            transactionYearMonthListHeights.value = {};
        }

        if (transactions.value && transactions.value.length) {
            const heights: Record<string, number> = getElementActualHeights('.transaction-month-list');

            for (let i = 0; i < transactions.value.length - 1; i++) {
                const transactionMonthList = transactions.value[i] as TransactionMonthList;
                const yearDashMonth = transactionMonthList.yearDashMonth;
                const domId = getTransactionMonthListDomId(yearDashMonth);
                const height = heights[domId];

                if (!transactionYearMonthListHeights.value[yearDashMonth] && isNumber(height)) {
                    transactionYearMonthListHeights.value[yearDashMonth] = height;
                }
            }
        }
    });
}

function setTransactionInvisibleYearMonthList(): void {
    if (!transactions.value || !transactions.value.length) {
        return;
    }

    for (let i = 0; i < transactions.value.length - 1; i++) {
        const transactionMonthList = transactions.value[i] as TransactionMonthList;
        const yearDashMonth = transactionMonthList.yearDashMonth;

        const titleDomId = getTransactionMonthTitleDomId(yearDashMonth);
        const titleRect = getElementBoundingRect(`#${titleDomId}`);

        if (!titleRect) {
            continue;
        }

        const listHeight = transactionYearMonthListHeights.value[yearDashMonth] || 0;
        const listRectTop = titleRect.top + titleRect.height;
        const listRectBottom = listRectTop + listHeight;
        const invisible = listRectTop > 2 * window.innerHeight || listRectBottom < -2 * window.innerHeight;

        if (invisible) {
            transactionInvisibleYearMonths.value[yearDashMonth] = true;
        } else {
            delete transactionInvisibleYearMonths.value[yearDashMonth];
        }
    }
}

function getCategoryListItemCheckedClass(category: TransactionCategory, queryCategoryIds: Record<string, boolean>): Record<string, boolean> {
    if (queryCategoryIds && queryCategoryIds[category.id]) {
        return {
            'list-item-checked': true
        };
    }

    if (category.subCategories) {
        for (const subCategory of category.subCategories) {
            if (queryCategoryIds && queryCategoryIds[subCategory.id]) {
                return {
                    'list-item-checked': true
                };
            }
        }
    }

    return {};
}

// What was just written down flashes once when the list shows it. Rows never move on their own.
const savedRowIds = ref<Set<string>>(new Set());
let savedRowsTimer: number | undefined;

watch(transactions, months => {
    if (pageType.value === TransactionListPageType.Gallery.type) {
        return;
    }

    const saved = takeSavedRows(months.flatMap(month => month.items.map(transaction => transaction.id)));

    if (saved.length) {
        savedRowIds.value = new Set(saved);
        window.clearTimeout(savedRowsTimer);
        // Cleared afterwards, so that a list drawn again does not flash again.
        savedRowsTimer = window.setTimeout(() => savedRowIds.value = new Set(), 1500);
    }
}, { deep: 1 });

// Another month or filter fades the new content in, as a whole. Another tab already slides.
const page = useTemplateRef<{ $el: HTMLElement }>('page');
let shownView: { pageType: number, params: string } | undefined;

function fadeInNewContent(): void {
    const view = { pageType: pageType.value, params: transactionsStore.getTransactionListPageParams(pageType.value) };
    const changed = shownView && shownView.pageType === view.pageType && shownView.params !== view.params;
    shownView = view;

    if (!changed || document.documentElement.classList.contains('ebk-still') || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return;
    }

    nextTick(() => {
        page.value?.$el.querySelectorAll('.month-summary, .transaction-calendar-container, .combination-list-wrapper')
            .forEach(block => block.animate([{ opacity: 0.2 }, { opacity: 1 }], { duration: 160, easing: 'ease-out' }));
    });
}

function init(): void {
    const initQuery = props.f7route.query;

    let dateRange: TimeRangeAndDateType | null = getDateRangeByDateType(initQuery['dateType'] ? parseInt(initQuery['dateType']) : undefined, firstDayOfWeek.value, fiscalYearStart.value);

    if (!dateRange && initQuery['dateType'] && initQuery['maxTime'] && initQuery['minTime'] &&
        (DateRange.isBillingCycle(parseInt(initQuery['dateType'])) || DateRange.isLastReconciledTimeRange(parseInt(initQuery['dateType'])) || initQuery['dateType'] === DateRange.Custom.type.toString()) &&
        parseInt(initQuery['maxTime']) > 0 && parseInt(initQuery['minTime']) > 0) {
        dateRange = {
            dateType: parseInt(initQuery['dateType']),
            maxTime: parseInt(initQuery['maxTime']),
            minTime: parseInt(initQuery['minTime'])
        };
    }

    transactionsStore.initTransactionListFilter({
        dateType: dateRange ? dateRange.dateType : undefined,
        maxTime: dateRange ? dateRange.maxTime : undefined,
        minTime: dateRange ? dateRange.minTime : undefined,
        type: initQuery['type'] && parseInt(initQuery['type']) > 0 ? parseInt(initQuery['type']) : undefined,
        categoryIds: initQuery['categoryIds'],
        accountIds: initQuery['accountIds'],
        tagFilter: initQuery['tagFilter'],
        keyword: initQuery['keyword'],
        matchMode: initQuery['matchMode'] && parseInt(initQuery['matchMode']) >= 0 ? parseInt(initQuery['matchMode']) : undefined
    });

    // A tab of another screen asks for its view; the calendar always shows one whole month.
    const requestedPageType = initQuery['pageType'] ? parseInt(initQuery['pageType']) : undefined;

    if (requestedPageType !== undefined && TransactionListPageType.valueOf(requestedPageType)) {
        pageType.value = requestedPageType;
        currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(query.value.minTime, currentCalendarDate.value);
    }

    reload();
}

function reload(done?: () => void): void {
    const force = !!done;

    if (!done) {
        loading.value = true;
    }

    const isGalleryMode = pageType.value === TransactionListPageType.Gallery.type;

    transactionInvisibleYearMonths.value = {};
    transactionYearMonthListHeights.value = {};

    Promise.all([
        accountsStore.loadAllAccounts({ force: false }),
        transactionCategoriesStore.loadAllCategories({ force: false }),
        transactionTagsStore.loadAllTags({ force: false })
    ]).then(() => {
        if (queryMonthlyData.value) {
            const currentMonthMinDate = parseDateTimeFromUnixTime(query.value.minTime);
            const currentYear = currentMonthMinDate.getGregorianCalendarYear();
            const currentMonth = currentMonthMinDate.getGregorianCalendarMonth();

            return transactionsStore.loadMonthlyAllTransactions({
                force: force,
                year: currentYear,
                month: currentMonth,
                mustHavePictures: isGalleryMode,
                withPictures: isGalleryMode || showPictureIndicatorInTransactionListPage.value,
                autoExpand: true,
                defaultCurrency: selectedAccountDefaultCurrency.value
            });
        } else {
            return transactionsStore.loadTransactions({
                force: force,
                reload: true,
                mustHavePictures: isGalleryMode,
                withPictures: isGalleryMode || showPictureIndicatorInTransactionListPage.value,
                autoExpand: true,
                defaultCurrency: selectedAccountDefaultCurrency.value
            });
        }
    }).then(data => {
        done?.();

        if (force) {
            showToast(data.isUpToDate ? 'Data is up to date' : 'Data has been updated');
        }

        loading.value = false;
        setTransactionMonthListHeights(true);
        fadeInNewContent();
    }).catch(error => {
        if (error.processed || done) {
            loading.value = false;
        }

        done?.();

        if (!error.processed) {
            if (!done) {
                loadingError.value = error;
            }

            showToast(error.message || error);
        }
    });
}

function loadMore(autoExpand: boolean): void {
    if (!hasMoreTransaction.value) {
        return;
    }

    if (loadingMore.value || loading.value) {
        return;
    }

    const isGalleryMode = pageType.value === TransactionListPageType.Gallery.type;

    loadingMore.value = true;

    transactionsStore.loadTransactions({
        reload: false,
        mustHavePictures: isGalleryMode,
        withPictures: isGalleryMode || showPictureIndicatorInTransactionListPage.value,
        autoExpand: autoExpand,
        defaultCurrency: selectedAccountDefaultCurrency.value
    }).then(() => {
        loadingMore.value = false;
        setTransactionMonthListHeights(false);
    }).catch(error => {
        loadingMore.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function changePageType(type: number): void {
    pageType.value = type;
    currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(query.value.minTime, currentCalendarDate.value);

    if (pageType.value === TransactionListPageType.Calendar.type) {
        const dateRange = getFullMonthDateRange(query.value.minTime, query.value.maxTime, firstDayOfWeek.value, fiscalYearStart.value);

        if (dateRange) {
            const changed = transactionsStore.updateTransactionListFilter({
                dateType: dateRange.dateType,
                maxTime: dateRange.maxTime,
                minTime: dateRange.minTime
            });

            if (changed) {
                currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(query.value.minTime, currentCalendarDate.value);
                reload();
            }
        }
    } else {
        reload();
    }
}

function changeDateFilter(dateType: number): void {
    if (dateType === DateRange.Custom.type) { // Custom
        if (!query.value.minTime || !query.value.maxTime) {
            customMaxDatetime.value = getCurrentUnixTime();
            customMinDatetime.value = getDayFirstDateTimeBySpecifiedUnixTime(customMaxDatetime.value).getUnixTime();
        } else {
            customMaxDatetime.value = query.value.maxTime;
            customMinDatetime.value = query.value.minTime;
        }

        if (pageType.value === TransactionListPageType.Calendar.type) {
            showCustomMonthSheet.value = true;
        } else {
            showCustomDateRangeSheet.value = true;
        }

        return;
    } else if (query.value.dateType === dateType) {
        return;
    }

    let dateRange: TimeRangeAndDateType | null = null;

    if (DateRange.isBillingCycle(dateType)) {
        dateRange = getDateRangeByBillingCycleDateType(dateType, firstDayOfWeek.value, fiscalYearStart.value, accountsStore.getAccountStatementDate(query.value.accountIds));
    } else if (DateRange.isLastReconciledTimeRange(dateType)) {
        dateRange = getDateRangeByLastReconciledTimeRangeDateType(dateType, allAccountsMap.value[query.value.accountIds]?.lastReconciledTime);
    } else {
        dateRange = getDateRangeByDateType(dateType, firstDayOfWeek.value, fiscalYearStart.value);
    }

    if (!dateRange) {
        return;
    }

    if (pageType.value === TransactionListPageType.Calendar.type) {
        currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(dateRange.minTime, currentCalendarDate.value);
        const fullMonthDateRange = getFullMonthDateRange(dateRange.minTime, dateRange.maxTime, firstDayOfWeek.value, fiscalYearStart.value);

        if (fullMonthDateRange) {
            dateRange = fullMonthDateRange;
            currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(dateRange.minTime, currentCalendarDate.value);
        }
    }

    const changed = transactionsStore.updateTransactionListFilter({
        dateType: dateRange.dateType,
        maxTime: dateRange.maxTime,
        minTime: dateRange.minTime
    });

    if (changed) {
        reload();
    }
}

function changeCustomDateFilter(minTime: number, maxTime: number): void {
    if (!minTime || !maxTime) {
        return;
    }

    let dateType: number | null = getDateTypeByBillingCycleDateRange(minTime, maxTime, firstDayOfWeek.value, fiscalYearStart.value, DateRangeScene.Normal, accountsStore.getAccountStatementDate(query.value.accountIds));

    if (!dateType) {
        dateType = getDateTypeByDateRange(minTime, maxTime, firstDayOfWeek.value, fiscalYearStart.value, DateRangeScene.Normal);
    }

    if (pageType.value === TransactionListPageType.Calendar.type) {
        currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(minTime, currentCalendarDate.value);
        const dateRange = getFullMonthDateRange(minTime, maxTime, firstDayOfWeek.value, fiscalYearStart.value);

        if (dateRange) {
            minTime = dateRange.minTime;
            maxTime = dateRange.maxTime;
            dateType = dateRange.dateType;
            currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(minTime, currentCalendarDate.value);
        }
    }

    const changed = transactionsStore.updateTransactionListFilter({
        dateType: dateType,
        maxTime: maxTime,
        minTime: minTime
    });

    showCustomDateRangeSheet.value = false;

    if (changed) {
        reload();
    }
}

function changeCustomMonthDateFilter(yearMonth: Year0BasedMonth): void {
    if (!yearMonth) {
        return;
    }

    const minTime = getYearMonthFirstUnixTime(yearMonth);
    const maxTime = getYearMonthLastUnixTime(yearMonth);
    const dateType = getDateTypeByDateRange(minTime, maxTime, firstDayOfWeek.value, fiscalYearStart.value, DateRangeScene.Normal);

    if (pageType.value === TransactionListPageType.Calendar.type) {
        currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(minTime, currentCalendarDate.value);
    }

    const changed = transactionsStore.updateTransactionListFilter({
        dateType: dateType,
        maxTime: maxTime,
        minTime: minTime
    });

    showCustomMonthSheet.value = false;

    if (changed) {
        reload();
    }
}

function shiftDateRange(minTime: number, maxTime: number, scale: number): void {
    if (query.value.dateType === DateRange.All.type) {
        return;
    }

    let newDateRange: TimeRangeAndDateType | null = null;

    if (DateRange.isBillingCycle(query.value.dateType) || query.value.dateType === DateRange.Custom.type) {
        newDateRange = getShiftedDateRangeAndDateTypeForBillingCycle(minTime, maxTime, scale, firstDayOfWeek.value, fiscalYearStart.value, DateRangeScene.Normal, accountsStore.getAccountStatementDate(query.value.accountIds));
    }

    if (!newDateRange) {
        newDateRange = getShiftedDateRangeAndDateType(minTime, maxTime, scale, firstDayOfWeek.value, fiscalYearStart.value, DateRangeScene.Normal);
    }

    if (pageType.value === TransactionListPageType.Calendar.type) {
        currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(newDateRange.minTime, currentCalendarDate.value);
        const fullMonthDateRange = getFullMonthDateRange(newDateRange.minTime, newDateRange.maxTime, firstDayOfWeek.value, fiscalYearStart.value);

        if (fullMonthDateRange) {
            newDateRange = fullMonthDateRange;
            currentCalendarDate.value = getValidMonthDayOrCurrentDayShortDate(newDateRange.minTime, currentCalendarDate.value);
        }
    }

    const changed = transactionsStore.updateTransactionListFilter({
        dateType: newDateRange.dateType,
        maxTime: newDateRange.maxTime,
        minTime: newDateRange.minTime
    });

    if (changed) {
        reload();
    }
}

function changeTypeFilter(type: number): void {
    if (query.value.type === type) {
        return;
    }

    let newCategoryFilter = undefined;

    if (type && query.value.categoryIds) {
        newCategoryFilter = '';

        for (const categoryId of keys(queryAllFilterCategoryIds.value)) {
            const category = allCategories.value[categoryId];

            if (category && category.type === transactionTypeToCategoryType(type)) {
                if (newCategoryFilter.length > 0) {
                    newCategoryFilter += ',';
                }

                newCategoryFilter += categoryId;
            }
        }
    }

    const changed = transactionsStore.updateTransactionListFilter({
        type: type,
        categoryIds: newCategoryFilter
    });

    if (changed) {
        reload();
    }
}

function changeCategoryFilter(categoryIds: string): void {
    if (query.value.categoryIds === categoryIds) {
        return;
    }

    const changed = transactionsStore.updateTransactionListFilter({
        categoryIds: categoryIds
    });

    if (changed) {
        reload();
    }
}

function filterMultipleCategories(): void {
    let navigateUrl = '/settings/filter/category?type=transactionListCurrent';

    if (TransactionType.Income <= query.value.type && query.value.type <= TransactionType.Transfer) {
        navigateUrl += '&allowCategoryTypes=' + transactionTypeToCategoryType(query.value.type);
    }

    props.f7router.navigate(navigateUrl);
}

function changeAccountFilter(accountIds: string): void {
    if (query.value.accountIds === accountIds) {
        return;
    }

    const changed = transactionsStore.updateTransactionListFilter({
        accountIds: accountIds
    });

    if (changed) {
        reload();
    }
}

function filterMultipleAccounts(): void {
    props.f7router.navigate('/settings/filter/account?type=transactionListCurrent');
}

function changeTagFilter(tagFilter: string): void {
    if (query.value.tagFilter === tagFilter) {
        return;
    }

    const changed = transactionsStore.updateTransactionListFilter({
        tagFilter: tagFilter
    });

    if (changed) {
        reload();
    }
}

function filterMultipleTags(): void {
    props.f7router.navigate('/settings/filter/tag?type=transactionListCurrent');
}

function toggleSearchbar(): void {
    if (!showSearchbar.value) {
        showSearchbar.value = true;
    } else {
        showSearchbar.value = false;

        if (query.value.keyword) {
            changeKeywordFilter('');
        }
    }
}

function changeKeywordFilter(keyword: string): void {
    if (query.value.keyword === keyword) {
        return;
    }

    const changed = transactionsStore.updateTransactionListFilter({
        keyword: keyword
    });

    if (changed) {
        reload();
    }
}

function changeAmountFilter(filterType: string): void {
    if (query.value.amountFilter === filterType) {
        return;
    }

    if (filterType) {
        props.f7router.navigate(`/transaction/filter/amount?type=${filterType}&value=${query.value.amountFilter}`);
        return;
    }

    const changed = transactionsStore.updateTransactionListFilter({
        amountFilter: filterType
    });

    if (changed) {
        reload();
    }
}

function duplicate(transaction: Transaction): void {
    props.f7router.navigate(`/transaction/add?id=${transaction.id}&type=${transaction.type}`);
}

function edit(transaction: Transaction): void {
    props.f7router.navigate(`/transaction/edit?id=${transaction.id}&type=${transaction.type}`);
}

function remove(transaction: Transaction | null, confirm: boolean): void {
    if (!transaction) {
        showAlert('An error occurred');
        return;
    }

    if (!confirm) {
        transactionToDelete.value = transaction;
        showDeleteActionSheet.value = true;
        return;
    }

    showDeleteActionSheet.value = false;
    transactionToDelete.value = null;
    showLoading();

    transactionsStore.deleteTransaction({
        transaction: transaction,
        defaultCurrency: selectedAccountDefaultCurrency.value,
        beforeResolve: (done) => {
            onSwipeoutDeleted(getTransactionDomId(transaction), done);
        }
    }).then(() => {
        hideLoading();
    }).catch(error => {
        hideLoading();

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function collapseTransactionMonthList(monthList: TransactionMonthList, collapse: boolean): void {
    transactionsStore.collapseMonthInTransactionList({
        monthList: monthList,
        collapse: collapse
    });

    if (!collapse && transactionInvisibleYearMonths.value[monthList.yearDashMonth]) {
        delete transactionInvisibleYearMonths.value[monthList.yearDashMonth];
    }
}

function onPopoverOpen(event: { $el: Framework7Dom }): void {
    scrollToSelectedItem(event.$el[0], '.popover-inner', '.popover-inner', 'li.list-item-selected');
}

function onCategoryPopoverOpen(event: { $el: Framework7Dom }): void {
    scrollToSelectedItem(event.$el[0], '.popover-inner', '.popover-inner', 'li.list-item-checked');
}

function onPageAfterIn(): void {
    if (transactionsStore.transactionListStateInvalid && !loading.value) {
        reload();
    }

    routeBackOnError(props.f7router, loadingError);
}

function onResize(): void {
    setTransactionMonthListHeights(true)
        .then(() => {
            setTransactionMonthListHeights(false);
        });
}

function onScroll(): void {
    setTransactionInvisibleYearMonthList();
}

function onTransactionMonthListCollapseStateChanged(): void {
    setTransactionMonthListHeights(false)
        .then(() => {
            setTransactionInvisibleYearMonthList();
        });
}

onMounted(() => {
    window.addEventListener('resize', onResize);
    onInfiniteScrolling(onScroll);
});

onUnmounted(() => {
    window.clearTimeout(savedRowsTimer);
    window.removeEventListener('resize', onResize);
});

init();
</script>

<style>
/* Month and totals share the line when they fit and wrap together instead of cutting the totals ("-R$ 6.1…"). */
.list.transaction-amount-list .item-title {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    column-gap: 8px;
    white-space: normal;
    padding-inline-end: 28px;
    position: relative;
}

.list.transaction-amount-list .item-title .combination-list-chevron-icon {
    position: absolute;
    inset-inline-end: 0;
    top: 50%;
    transform: translateY(-50%);
}

.list.transaction-amount-list .transaction-amount-statistics {
    white-space: nowrap;
}

.list.transaction-amount-list .transaction-amount-statistics > span {
    margin-inline-end: 8px;
    font-weight: normal;
}

.filter-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    min-height: 40px;
    margin: 8px calc(16px + var(--f7-safe-area-right)) 0 calc(8px + var(--f7-safe-area-left));
}

.filter-row .filter-period {
    display: flex;
    align-items: center;
    min-width: 0;
}

.filter-row .filter-period > .link {
    min-width: 36px;
    min-height: 40px;
    justify-content: center;
}

.filter-row .filter-period-name {
    color: var(--f7-text-color);
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    display: block;
    line-height: 40px;
}

.filter-row .filter-period-name::first-letter {
    text-transform: uppercase;
}

.filter-row .filter-button {
    flex: 0 0 auto;
    gap: 6px;
    height: 36px;
    padding: 0 14px;
    border-radius: 999px;
    background: var(--f7-list-strong-bg-color);
    color: var(--f7-text-color);
    font-weight: 600;
}

.filter-row .filter-button i {
    font-size: 18px;
}

.filter-row .filter-button-active {
    background: #e6eafa;
    color: #2f4cc0;
}

.dark .filter-row .filter-button-active {
    background: var(--ebk-dark-selected);
    color: var(--ebk-dark-brand);
}

.month-summary {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 12px;
    margin: 8px calc(16px + var(--f7-safe-area-right)) 0 calc(16px + var(--f7-safe-area-left));
    padding: 14px 16px;
    border-radius: 16px;
    background: var(--f7-list-strong-bg-color);
}

.month-summary-item {
    display: flex;
    flex: 1 1 auto;
    flex-direction: column;
    font-size: 12px;
    white-space: nowrap;
}

.month-summary-item strong {
    font-size: 16px;
}

.transaction-day-header {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    margin: 12px calc(16px + var(--f7-safe-area-right)) 6px calc(16px + var(--f7-safe-area-left));
    font-size: 13px;
    font-weight: 600;
    color: var(--f7-list-item-footer-text-color);
}

.combination-list-wrapper .transaction-month-list .list.transaction-day-card {
    margin-top: 0;
    margin-bottom: 0;
}

.list.transaction-info-list li.transaction-info .item-content {
    min-height: 56px;
}

.list.transaction-info-list li.transaction-info .item-media .transaction-icon {
    justify-content: center;
    width: 36px;
    height: 36px;
}

.list.transaction-info-list li.transaction-info .item-title-row {
    padding-inline-end: 0;
}

.list.transaction-info-list li.transaction-info .item-title-row::before {
    display: none;
}

.list.transaction-info-list li.transaction-info .item-title,
.list.transaction-info-list li.transaction-info .item-subtitle {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.list.transaction-info-list li.transaction-info .item-subtitle {
    font-size: 13px;
    color: var(--f7-list-item-footer-text-color);
}

.list.transaction-info-list li.transaction-info .item-after {
    flex-shrink: 0;
}

.list.transaction-info-list li.transaction-info .swipe-edit {
    background-color: #27306b;
}

.filter-sheet {
    height: auto;
    max-height: 85%;
}

.filter-sheet .page-content {
    max-height: 85vh;
}

.filter-sheet-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 20px 4px;
    font-size: 17px;
}

.list.transaction-info-list li.transaction-info .chip.transaction-tag {
    --f7-chip-media-size: var(--ebk-transaction-tag-chip-media-size);
    --f7-chip-media-font-size: var(--ebk-transaction-tag-chip-font-size);
    --f7-chip-font-size: var(--ebk-transaction-tag-chip-font-size);
    --f7-chip-height: var(--ebk-transaction-tag-chip-height);
    --f7-chip-text-color: var(--f7-list-item-footer-text-color);
    --f7-chip-bg-color: var(--ebk-transaction-tag-chip-bg-color);
    margin-inline-end: 4px;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
}

.list.transaction-info-list li.transaction-info .chip.transaction-tag .chip-media+.chip-label {
    margin-inline-start: 0;
}

.date-popover-menu .popover-inner,
.category-popover-menu .popover-inner,
.account-popover-menu .popover-inner,
.type-popover-menu .popover-inner,
.amount-popover-menu .popover-inner,
.tag-popover-menu .popover-inner {
    max-height: 400px;
    overflow-y: auto;
}

.tag-popover-menu .transaction-tag-group {
    background-color: inherit;

    > small {
        overflow: hidden;
        text-overflow: ellipsis;
    }
}

.transaction-gallery-list.list > ul {
    overflow: hidden;
}

.transaction-gallery-list.list > ul::before,
.transaction-gallery-list.list > ul::after {
    display: none;
}

.transaction-gallery-container > .item-content {
    padding: 0;
}

.transaction-gallery-container > .item-content > .item-inner {
    padding: 0;
    min-height: 0;
}

.transaction-gallery-container > .item-content > .item-inner::after {
    display: none;
}

.transaction-gallery-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    width: 100%;
}

@media (min-width: 480px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(4, 1fr);
    }
}

@media (min-width: 640px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(5, 1fr);
    }
}

@media (min-width: 800px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(6, 1fr);
    }
}

@media (min-width: 960px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(7, 1fr);
    }
}

@media (min-width: 1024px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(8, 1fr);
    }
}

@media (min-width: 1280px) {
    .transaction-gallery-grid {
        grid-template-columns: repeat(9, 1fr);
    }
}

.transaction-picture-cell {
    position: relative;
    display: block;
    aspect-ratio: 1;
    overflow: hidden;
    background-color: var(--f7-list-bg-color);
}

.transaction-picture-img {
    width: 100%;
    height: 100%;
    display: block;
}
</style>

<style>
/* The entry that was just saved flashes once. */
@keyframes movements-saved {
    0%, 35% {
        background-color: rgba(var(--f7-theme-color-rgb), 0.22);
    }
}

@keyframes movements-rise {
    from {
        opacity: 0;
        transform: translateY(14px) scale(0.98);
    }
}

@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .list.transaction-info-list li.transaction-saved .item-content {
        animation: movements-saved 1.4s ease;
    }

    /* The list can be long: only the top of the screen and the first card come in, not every card
       as styles/mobile/base/_motion.scss does elsewhere. */
    :root:not(.ebk-still) .page.movements-page.movements-page .page-content .list.inset {
        animation: none;
    }

    :root:not(.ebk-still) .page.movements-page.movements-page:not([data-ebk-entered], [data-ebk-slide]) .page-content {
        .filter-row,
        .month-summary,
        .movements-first-month .block-title,
        .movements-first-month .transaction-day-header:first-of-type,
        .movements-first-month .transaction-day-header:first-of-type + .list.inset {
            animation: movements-rise 240ms var(--ebk-enter) 30ms backwards;
        }

        .month-summary {
            animation-delay: 60ms;
        }

        .movements-first-month .block-title {
            animation-delay: 90ms;
        }

        .movements-first-month .transaction-day-header:first-of-type,
        .movements-first-month .transaction-day-header:first-of-type + .list.inset {
            animation-delay: 120ms;
        }
    }
}
</style>
