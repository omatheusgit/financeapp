<template>
    <f7-page :class="{ 'quick-entry-page': isQuickEntry }" @page:afterin="onPageAfterIn" @page:beforeout="onPageBeforeOut">
        <f7-navbar>
            <f7-nav-left :class="{ 'disabled': loading }" v-if="isQuickEntry">
                <f7-link icon-f7="xmark" :aria-label="tt('Close')" @click="f7router.back()"></f7-link>
            </f7-nav-left>
            <f7-nav-left :class="{ 'disabled': loading }" :back-link="tt('Back')" v-else></f7-nav-left>
            <f7-nav-title :title="tt(title)"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true, 'disabled': loading }" v-if="mode !== TransactionEditPageMode.View || transaction.type !== TransactionType.ModifyBalance">
                <screen-help :path="f7route.path" />
                <f7-link icon-f7="pencil" :aria-label="tt('Edit')" @click="edit" v-if="canEdit"></f7-link>
                <f7-link icon-f7="ellipsis" :aria-label="tt('More')" @click="showMoreActionSheet = true"></f7-link>
                <f7-link icon-f7="checkmark_alt" :class="{ 'disabled': inputIsEmpty || submitting || recognizing }" :aria-label="tt('Save')" @click="save(AfterSaveAction.GoBack)" v-if="mode !== TransactionEditPageMode.View && !isQuickEntry"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <f7-block :class="{ 'subnav-segmented-bar': true, 'disabled': loading }" v-if="!isQuickEntry">
            <f7-segmented strong round :class="{ 'readonly': pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit }">
                <f7-button round :text="tt('Expense')" :active="transaction.type === TransactionType.Expense"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Expense"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="transaction.type = TransactionType.Expense"></f7-button>
                <f7-button round :text="tt('Income')" :active="transaction.type === TransactionType.Income"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Income"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="transaction.type = TransactionType.Income"></f7-button>
                <f7-button round :text="tt('Transfer')" :active="transaction.type === TransactionType.Transfer"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Transfer"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="transaction.type = TransactionType.Transfer"></f7-button>
                <f7-button round :text="tt('Modify Balance')" :active="transaction.type === TransactionType.ModifyBalance"
                           v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && transaction.type === TransactionType.ModifyBalance"></f7-button>
            </f7-segmented>
        </f7-block>

        <f7-block class="margin-vertical-half" v-if="!isQuickEntry && !loading && frequentEntries.length">
            <div class="text-color-gray">{{ tt('Repeat a frequent entry') }}</div>
            <div>
                <f7-chip class="margin-right-half margin-top-half" :key="entry.comment" :text="entry.label"
                         v-for="entry in frequentEntries" @click="applyFrequentEntry(entry)"></f7-chip>
            </div>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half skeleton-text" v-if="loading">
            <f7-list-input label="Template Name" placeholder="Template Name" v-if="pageTypeAndMode?.type === TransactionEditPageType.Template"></f7-list-input>
            <f7-list-item
                class="transaction-edit-amount ebk-large-amount"
                header="Expense Amount" title="0.00">
            </f7-list-item>
            <f7-list-item
                class="transaction-edit-amount ebk-large-amount"
                header="Transfer In Amount" title="0.00" v-if="transaction.type === TransactionType.Transfer">
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow" header="Category" title="Category Names" v-if="transaction.type !== TransactionType.ModifyBalance"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Account" title="Account Name"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Destination Account" title="Account Name" v-if="transaction.type === TransactionType.Transfer"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Date" title="YYYY/MM/DD" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Scheduled Transaction Frequency" title="Every XXXXX" v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow list-item-no-item-after" header="Transaction Timezone" title="(UTC XX:XX) System Default" link="#" :no-chevron="mode === TransactionEditPageMode.View" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction || (pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type)"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow" header="Geographic Location" title="No Location" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"></f7-list-item>
            <f7-list-item header="Tags">
                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin">
                        <f7-chip class="transaction-edit-tag" text="None"></f7-chip>
                    </f7-block>
                </template>
            </f7-list-item>
            <f7-list-input type="textarea" label="Description" placeholder="Your transaction description (optional)"></f7-list-input>
        </f7-list>

        <quick-entry v-model="transaction" v-else-if="isQuickEntry"
                     :is-add="mode === TransactionEditPageMode.Add"
                     :saving="submitting || recognizing"
                     :frequent-entries="frequentEntries"
                     :suggestion="suggestion?.name"
                     :source-account-name="sourceAccountName"
                     :destination-account-name="destinationAccountName"
                     :date-text="quickEntryDate"
                     :tags-text="quickEntryTags"
                     :account-balance-text="accountBalanceText"
                     @tags="showTransactionTagSheet = true"
                     @save="save(AfterSaveAction.GoBack)"
                     @frequent="applyFrequentEntry"
                     @suggestion="applySuggestion"
                     @categories="showCategorySheet = true"
                     @source-account="showSourceAccountSheet = true"
                     @destination-account="showDestinationAccountSheet = true"
                     @destination-amount="showDestinationAmountSheet = true"
                     @date="showDateTimeDialog"
                     @details="showDetails = true">
            <template #note>
                <fiado-mark-fields v-model="fiadoMarked" v-model:person="fiadoPerson" v-if="fiadoAvailable" />
            </template>
        </quick-entry>

        <template v-if="isQuickEntry && !loading">
            <account-picker-sheet :title="tt(getEntryAccountLabel(transaction.type, false, accountsStore.allAccountsMap[transaction.sourceAccountId]))"
                                  :items="allVisibleCategorizedAccounts" :balance-text="accountBalanceText"
                                  v-model:show="showSourceAccountSheet" v-model="transaction.sourceAccountId" />
            <account-picker-sheet :title="tt(getEntryAccountLabel(transaction.type, true, accountsStore.allAccountsMap[transaction.destinationAccountId]))"
                                  :items="allVisibleCategorizedAccounts" :balance-text="accountBalanceText"
                                  v-model:show="showDestinationAccountSheet" v-model="transaction.destinationAccountId"
                                  v-if="transaction.type === TransactionType.Transfer" />
        </template>

        <div class="quick-details-backdrop" v-if="isQuickEntry && showDetails" @click="showDetails = false"></div>

        <!-- With the quick entry, this form is the "Details" panel; its pickers keep working while it is hidden. -->
        <f7-list form strong inset dividers class="margin-vertical-half"
                 :class="{ 'quick-details': isQuickEntry, 'quick-details-open': showDetails, 'quick-details-more': showMoreDetails }" v-if="!loading">
            <li class="quick-details-header" v-if="isQuickEntry">
                <strong>{{ tt('Details') }}</strong>
                <f7-link :text="tt('Done')" @click="showDetails = false"></f7-link>
            </li>
            <f7-list-input
                type="text"
                autocomplete="off"
                clear-button
                :label="tt('Template Name')"
                :placeholder="tt('Template Name')"
                v-model:value="transaction.name"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate"
            ></f7-list-input>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="transaction-edit-amount"
                link="#" no-chevron
                :class="sourceAmountClass"
                :header="sourceAmountTitle"
                :title="getDisplayAmount(parseBigDecimal(transaction.sourceAmount), transaction.hideAmount, sourceAccountCurrency)"
                @click="showSourceAmountSheet = true"
            >
                <number-pad-sheet :min-value="TRANSACTION_MIN_AMOUNT"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="sourceAccountCurrency"
                                  v-model:show="showSourceAmountSheet"
                                  v-model="transaction.sourceAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="transaction-edit-amount text-color-primary"
                link="#" no-chevron
                :class="destinationAmountClass"
                :header="transferInAmountTitle"
                :title="getDisplayAmount(parseBigDecimal(transaction.destinationAmount), transaction.hideAmount, destinationAccountCurrency)"
                @click="showDestinationAmountSheet = true"
                v-if="transaction.type === TransactionType.Transfer"
            >
                <number-pad-sheet :min-value="TRANSACTION_MIN_AMOUNT"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="destinationAccountCurrency"
                                  v-model:show="showDestinationAmountSheet"
                                  v-model="transaction.destinationAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                key="expenseCategorySelection"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Expense"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleExpenseCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.expenseCategoryId, allCategories[CategoryType.Expense]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.expenseCategoryId, allCategories[CategoryType.Expense]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleExpenseCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
                <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                           primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                           primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                           secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                           secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                           secondary-hidden-field="hidden"
                                           :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                           :items="allCategories[CategoryType.Expense]"
                                           :allow-create="mode !== TransactionEditPageMode.View" primary-value-field="id"
                                           @create="onQuickCreateCategory(CategoryType.Expense, 'expenseCategoryId', $event)"
                                           v-model:show="showCategorySheet"
                                           v-model="transaction.expenseCategoryId">
                </tree-view-selection-sheet>
            </f7-list-item>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                key="incomeCategorySelection"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Income"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleIncomeCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.incomeCategoryId, allCategories[CategoryType.Income]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.incomeCategoryId, allCategories[CategoryType.Income]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleIncomeCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
                <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                           primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                           primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                           secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                           secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                           secondary-hidden-field="hidden"
                                           :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                           :items="allCategories[CategoryType.Income]"
                                           :allow-create="mode !== TransactionEditPageMode.View" primary-value-field="id"
                                           @create="onQuickCreateCategory(CategoryType.Income, 'incomeCategoryId', $event)"
                                           v-model:show="showCategorySheet"
                                           v-model="transaction.incomeCategoryId">
                </tree-view-selection-sheet>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title list-item-title-hide-overflow quick-order-category"
                key="transferCategorySelection"
                link="#" no-chevron
                :class="{ 'disabled': !hasVisibleTransferCategories, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Transfer"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleTransferCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.transferCategoryId, allCategories[CategoryType.Transfer]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.transferCategoryId, allCategories[CategoryType.Transfer]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleTransferCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
                <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                           primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                           primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                           secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                           secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                           secondary-hidden-field="hidden"
                                           :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                           :items="allCategories[CategoryType.Transfer]"
                                           v-model:show="showCategorySheet"
                                           v-model="transaction.transferCategoryId">
                </tree-view-selection-sheet>
            </f7-list-item>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'disabled': !allVisibleAccounts.length || (mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance), 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt(sourceAccountTitle)"
                :title="sourceAccountName"
                @click="showSourceAccountSheet = true"
            >
                <two-column-list-item-selection-sheet primary-key-field="id" primary-value-field="category"
                                                      primary-title-field="name" primary-footer-field="displayBalance"
                                                      primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
                                                      primary-sub-items-field="accounts"
                                                      :primary-title-i18n="true"
                                                      secondary-key-field="id" secondary-value-field="id"
                                                      secondary-title-field="name" secondary-footer-field="displayBalance"
                                                      secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
                                                      :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
                                                      :items="allVisibleCategorizedAccounts"
                                                      v-model:show="showSourceAccountSheet"
                                                      v-model="transaction.sourceAccountId"
                                                      v-if="!isQuickEntry">
                </two-column-list-item-selection-sheet>
            </f7-list-item>

            <f7-list-item :data-quick="isQuickEntry ? 'hidden' : undefined"
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'disabled': !allVisibleAccounts.length, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Destination Account')"
                :title="destinationAccountName"
                v-if="transaction.type === TransactionType.Transfer"
                @click="showDestinationAccountSheet = true"
            >
                <two-column-list-item-selection-sheet primary-key-field="id" primary-value-field="category"
                                                      primary-title-field="name" primary-footer-field="displayBalance"
                                                      primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
                                                      primary-sub-items-field="accounts"
                                                      :primary-title-i18n="true"
                                                      secondary-key-field="id" secondary-value-field="id"
                                                      secondary-title-field="name" secondary-footer-field="displayBalance"
                                                      secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
                                                      :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
                                                      :items="allVisibleCategorizedAccounts"
                                                      v-model:show="showDestinationAccountSheet"
                                                      v-model="transaction.destinationAccountId"
                                                      v-if="!isQuickEntry">
                </two-column-list-item-selection-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title quick-order-time"
                link="#" no-chevron
                :class="{ 'disabled': mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance, 'readonly': mode === TransactionEditPageMode.View && transaction.utcOffset === currentTimezoneOffsetMinutes }"
                :header="tt('Date')"
                :title="transactionDisplayDate"
                @click="showDateTimeDialog"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"
            >
                <date-time-selection-sheet date-only
                                           :timezone-utc-offset="transaction.utcOffset"
                                           :model-value="transaction.time"
                                           v-model:show="showTransactionDateTimeSheet"
                                           @update:model-value="updateTransactionTime">
                </date-time-selection-sheet>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Scheduled Transaction Frequency')"
                :title="transactionDisplayScheduledFrequency"
                @click="showTransactionScheduledFrequencySheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <schedule-frequency-sheet v-model:show="showTransactionScheduledFrequencySheet"
                                          v-model:type="transaction.scheduledFrequencyType"
                                          v-model="transaction.scheduledFrequency">
                </schedule-frequency-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Start Date')"
                :title="transactionDisplayScheduledStartDate"
                @click="showScheduledStartDateSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <date-selection-sheet v-model:show="showScheduledStartDateSheet"
                                      v-model="transaction.scheduledStartDate">
                </date-selection-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('End Date')"
                :title="transactionDisplayScheduledEndDate"
                @click="showScheduledEndDateSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <date-selection-sheet v-model:show="showScheduledEndDateSheet"
                                      v-model="transaction.scheduledEndDate">
                </date-selection-sheet>
            </f7-list-item>

            <f7-list-item
                :no-chevron="mode === TransactionEditPageMode.View"
                link="#"
                class="list-item-with-header-and-title list-item-title-hide-overflow list-item-no-item-after quick-advanced"
                :class="{ 'disabled': mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Transaction Timezone')"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction || (pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type)"
                @click="showTimezonePopup = true"
            >
                <template #title>
                    <f7-block class="list-item-custom-title no-padding no-margin">
                        <span>{{ `(${transactionDisplayTimezone})` }}</span>
                        <span class="transaction-edit-timezone-name" v-if="transaction.timeZone || transaction.timeZone === ''">{{ transactionDisplayTimezoneName }}</span>
                        <span class="transaction-edit-timezone-name" v-else-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && !transaction.timeZone && transaction.timeZone !== ''">{{ transactionTimezoneTimeDifference }}</span>
                    </f7-block>
                </template>
                <list-item-selection-popup value-type="item"
                                           key-field="name" value-field="name"
                                           title-field="displayNameWithUtcOffset"
                                           :title="tt('Transaction Timezone')"
                                           :enable-filter="true"
                                           :filter-placeholder="tt('Timezone')"
                                           :filter-no-items-text="tt('No results')"
                                           :items="allTimezones"
                                           :model-value="transaction.timeZone"
                                           v-model:show="showTimezonePopup"
                                           @update:model-value="updateTransactionTimezone">
                </list-item-selection-popup>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                class="list-item-with-header-and-title list-item-title-hide-overflow quick-advanced"
                :class="{ 'readonly': mode === TransactionEditPageMode.View && !transaction.geoLocation }"
                :header="tt('Geographic Location')"
                @click="showGeoLocationActionSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"
            >
                <template #title>
                    <f7-block class="list-item-custom-title no-padding no-margin">
                        <span v-if="transaction.geoLocation">{{ `(${formatCoordinate(transaction.geoLocation)})` }}</span>
                        <span v-else-if="!transaction.geoLocation">{{ geoLocationStatusInfo }}</span>
                    </f7-block>
                </template>

                <map-sheet :readonly="mode === TransactionEditPageMode.View"
                           v-model="transaction.geoLocation"
                           v-model:set-geo-location-by-click-map="setGeoLocationByClickMap"
                           v-model:show="showGeoLocationMapSheet">
                </map-sheet>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                class="quick-order-tags"
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Tags')"
                @click="showTransactionTagSheet = true"
            >
                <transaction-tag-selection-sheet :allow-add-new-tag="true" :enable-filter="true"
                                                 v-model:show="showTransactionTagSheet"
                                                 v-model="transaction.tagIds">
                </transaction-tag-selection-sheet>

                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin" v-if="transaction.tagIds && transaction.tagIds.length">
                        <f7-chip media-text-color="var(--f7-chip-text-color)" class="transaction-edit-tag"
                                 :text="allTagsMap[tagId]?.name ?? ''"
                                 :key="tagId"
                                 v-for="tagId in transaction.tagIds">
                            <template #media>
                                <f7-icon f7="number"></f7-icon>
                            </template>
                        </f7-chip>
                    </f7-block>
                    <f7-block class="margin-top-half no-padding no-margin" v-else-if="!transaction.tagIds || !transaction.tagIds.length">
                        <f7-chip class="transaction-edit-tag" :text="tt('None')">
                        </f7-chip>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-item
                class="transaction-pictures-item quick-order-pictures"
                link="#" no-chevron
                :header="tt('Pictures')"
                v-if="showTransactionPictures || (transaction.pictures && transaction.pictures.length > 0)"
            >
                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin" :class="{ 'readonly': submitting || uploadingPicture || removingPictureId }">
                        <swiper-container
                            :pagination="false"
                            :space-between="10"
                            :slides-per-view="'auto'"
                            class="transaction-pictures"
                        >
                            <swiper-slide class="transaction-picture-container" :key="picIdx"
                                          v-for="(pictureInfo, picIdx) in transaction.pictures"
                                          @click="viewOrRemovePicture(pictureInfo)">
                                <div class="transaction-picture">
                                    <div class="display-flex justify-content-center align-items-center transaction-picture-control-backdrop"
                                         v-if="mode === TransactionEditPageMode.Add || mode === TransactionEditPageMode.Edit">
                                        <f7-icon class="picture-control-icon picture-remove-icon" f7="trash" :aria-label="tt('Remove Picture')" v-if="pictureInfo.pictureId !== removingPictureId"></f7-icon>
                                        <f7-preloader color="white" :size="28" v-if="pictureInfo.pictureId === removingPictureId" />
                                    </div>
                                    <image-box style="height: 100%" alt="picture" :src="getTransactionPictureUrl(pictureInfo)">
                                        <template #error>
                                            {{ tt('Failed to load image, please check whether the config "domain" and "root_url" are set correctly.') }}
                                        </template>
                                    </image-box>
                                </div>
                            </swiper-slide>
                            <swiper-slide @click="showOpenPictureDialog" v-if="canAddTransactionPicture">
                                <div class="display-flex justify-content-center align-items-center transaction-picture transaction-picture-add">
                                    <f7-icon class="picture-control-icon" f7="plus" :aria-label="tt('Add Picture')" v-if="!uploadingPicture"></f7-icon>
                                    <f7-preloader :size="28" v-if="uploadingPicture" />
                                </div>
                            </swiper-slide>
                        </swiper-container>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-input type="select" class="quick-order-goal" :label="tt('Is it for a goal?')"
                           :value="goalId" @change="goalId = $event.target.value"
                           v-if="showGoalSelect">
                <option value="">{{ tt('None') }}</option>
                <option :key="goal.id" :value="goal.id" v-for="goal in activeGoals">{{ goal.name }}</option>
            </f7-list-input>

            <li class="quick-details-toggle" v-if="isQuickEntry">
                <a href="#" :aria-expanded="showMoreDetails" @click.prevent="showMoreDetails = !showMoreDetails">
                    {{ tt(showMoreDetails ? 'Less' : 'More: time zone and location') }}
                </a>
            </li>

            <f7-list-button v-if="suggestion && !isQuickEntry" @click="applySuggestion">{{ tt('format.misc.useSuggestedCategory', { name: suggestion.name }) }}</f7-list-button>

            <f7-list-input
                type="textarea"
                class="transaction-edit-comment"
                :data-quick="isQuickEntry ? 'hidden' : undefined"
                style="height: auto"
                autocomplete="off"
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :label="transactionDescriptionTitle"
                :placeholder="mode !== TransactionEditPageMode.View ? tt('Your transaction description (optional)') : ''"
                v-textarea-auto-size
                v-model:value="transaction.comment"
            ></f7-list-input>
        </f7-list>

        <f7-actions close-by-outside-click close-on-escape :opened="showGeoLocationActionSheet" @actions:closed="showGeoLocationActionSheet = false">
            <f7-actions-group>
                <f7-actions-button v-if="mode !== TransactionEditPageMode.View" @click="updateGeoLocation(true)">{{ tt('Update Geographic Location') }}</f7-actions-button>
                <f7-actions-button v-if="mode !== TransactionEditPageMode.View" @click="clearGeoLocation">{{ tt('Clear Geographic Location') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="!!getMapProvider()">
                <f7-actions-button :class="{ 'disabled': !transaction.geoLocation }" @click="setGeoLocationByClickMap = false; showGeoLocationMapSheet = true">{{ tt('Show on the map') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showMoreActionSheet" @actions:closed="showMoreActionSheet = false">
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View && pageTypeAndMode?.type === TransactionEditPageType.Transaction && isTransactionFromAITextRecognitionEnabled()">
                <f7-actions-button @click="recognizeFromClipboard">{{ tt('AI Clipboard Text Recognition') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Transfer">
                <f7-actions-button @click="swapTransactionData(true, false)">{{ tt('Swap Account') }}</f7-actions-button>
                <f7-actions-button @click="swapTransactionData(false, true)">{{ tt('Swap Amount') }}</f7-actions-button>
                <f7-actions-button @click="swapTransactionData(true, true)">{{ tt('Swap Account and Amount') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View">
                <f7-actions-button v-if="isSupportClipboard && !isiOS()" @click="pasteAmount('sourceAmount')">{{ tt('Paste Amount') }}</f7-actions-button>
                <f7-actions-button v-if="isSupportClipboard && !isiOS() && transaction.type === TransactionType.Transfer" @click="pasteAmount('destinationAmount')">{{ tt('Paste Destination Amount') }}</f7-actions-button>
                <f7-actions-button v-if="transaction.hideAmount" @click="transaction.hideAmount = false">{{ tt('Show Amount') }}</f7-actions-button>
                <f7-actions-button v-if="!transaction.hideAmount" @click="transaction.hideAmount = true">{{ tt('Hide Amount') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && (mode === TransactionEditPageMode.Add || mode === TransactionEditPageMode.Edit) && isTransactionPicturesEnabled() && !showTransactionPictures">
                <f7-actions-button @click="showPicturesField">{{ tt('Add Picture') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode === TransactionEditPageMode.View && transaction.type !== TransactionType.ModifyBalance">
                <f7-actions-button @click="duplicate(false, false)">{{ tt('Duplicate') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(true, false)">{{ tt('Duplicate (With Time)') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(false, true)" v-if="transaction.geoLocation">{{ tt('Duplicate (With Geographic Location)') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(true, true)" v-if="transaction.geoLocation">{{ tt('Duplicate (With Time and Geographic Location)') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <template #fixed v-if="!isQuickEntry && (quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomLeftFloating.type || quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomCenterFloating.type || quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomRightFloating.type)">
            <f7-fab id="quick-save-button" :class="{ 'disabled': inputIsEmpty || submitting || recognizing }" :position="quickSaveButtonFloatingPosition"
                    :text="tt(quickSaveButtonTitle)"
                    @click="quickSave" v-if="mode !== TransactionEditPageMode.View">
            </f7-fab>
        </template>

        <f7-toolbar id="quick-save-button" class="compact-tabbar" tabbar bottom v-if="!isQuickEntry && quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomFixed.type && mode !== TransactionEditPageMode.View">
            <f7-link :class="{ 'disabled': inputIsEmpty || submitting || recognizing }" @click="quickSave">
                <span class="tabbar-primary-link">{{ tt(quickSaveButtonTitle) }}</span>
            </f7-link>
        </f7-toolbar>

        <f7-popover class="quick-save-popover" target-el="#quick-save-button"
                    v-model:opened="showQuickSavePopover">
            <f7-list>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndGoBack.name)"
                              @click="save(AfterSaveAction.GoBack)"></f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndAddNewTransaction.name)"
                              @click="save(AfterSaveAction.StayWithNewTransaction)"></f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndKeepCurrentData.name)"
                              @click="save(AfterSaveAction.StayWithCurrentTransaction)"></f7-list-item>
            </f7-list>
        </f7-popover>

        <a-i-text-recognition-sheet :initial-text="pastedText" v-model:show="showAITextRecognitionSheet" @text:confirm="recognizeText" />
        <f7-photo-browser ref="pictureBrowser" type="popup" navbar-of-text="/"
                          :navbar-show-count="true" :exposition="false"
                          :photos="transactionPictures" :thumbs="transactionThumbs" />
        <input ref="pictureInput" type="file" style="display: none" :accept="`${SUPPORTED_IMAGE_EXTENSIONS};capture=camera`" @change="onUploadPicture($event)" />
    </f7-page>
</template>

<script setup lang="ts">
import ScreenHelp from '@/components/mobile/ScreenHelp.vue';
import QuickEntry from '@/components/mobile/QuickEntry.vue';
import FiadoMarkFields from '@/components/mobile/FiadoMarkFields.vue';
import AccountPickerSheet from '@/components/mobile/AccountPickerSheet.vue';
import { ref, computed, useTemplateRef, nextTick, watch } from 'vue';
import { f7 } from 'framework7-vue';
import type { PhotoBrowser, Router } from 'framework7/types';

import { useI18n } from '@/locales/helpers.ts';
import { announceTransactionSaved } from '@/lib/announce_saved.ts';
import { useI18nUIComponents, isiOS, showLoading, hideLoading, closeAllDialog } from '@/lib/ui/mobile.ts';
import {
    TransactionEditPageMode,
    TransactionEditPageType,
    GeoLocationStatus,
    AfterSaveAction,
    useTransactionEditPageBase
} from '@/views/base/transactions/TransactionEditPageBase.ts';
import { useFiadoMark } from '@/views/base/finance/loans/fiadoMark.ts';
import { getEntryAccountBalance, getEntryAccountLabel } from '@/lib/finance_entry_account.ts';
import { useFrequentEntries } from '@/lib/finance_frequent_entries.ts';
import { useCategorySuggestion } from '@/lib/finance_category_suggestion.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useOfflineQueueStore } from '@/stores/offlineQueue.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';

import { CategoryType } from '@/core/category.ts';
import {
    TransactionType,
    TransactionEditScopeType,
    TransactionQuickSaveButtonStyle,
    TransactionQuickAddButtonActionType
} from '@/core/transaction.ts';
import { ScheduledTemplateFrequencyType, TemplateType } from '@/core/template.ts';
import { KnownFileType } from '@/core/file.ts';

import { TRANSACTION_MAX_AMOUNT, TRANSACTION_MIN_AMOUNT } from '@/consts/transaction.ts';
import { KnownErrorCode } from '@/consts/api.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';

import { TransactionTemplate } from '@/models/transaction_template.ts';
import type { TransactionPictureInfoBasicResponse } from '@/models/transaction_picture_info.ts';
import { Transaction } from '@/models/transaction.ts';
import type { Account } from '@/models/account.ts';
import type { GoalResponse } from '@/models/finance_goal.ts';

import { isDefined } from '@/lib/common.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import {
    getCurrentUnixTime,
    getTimezoneOffsetMinutes,
    parseDateTimeFromUnixTimeWithTimezoneOffset
} from '@/lib/datetime.ts';
import { getNextEntryUrl } from '@/lib/entry_date.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { quickCreatePrimaryCategory, quickCreateSubCategory } from '@/lib/quick_category.ts';
import services from '@/lib/services.ts';
import { buildTransactionGoalContribution } from '@/lib/finance/goals.ts';
import { getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName } from '@/lib/category.ts';
import { type SetTransactionOptions } from '@/lib/transaction.ts';
import {
    isTransactionFromAITextRecognitionEnabled,
    isTransactionPicturesEnabled,
    getMapProvider
} from '@/lib/server_settings.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import logger from '@/lib/logger.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
    autoUploadPicture?: File;
    autoRecognizeClipboardText?: string;
}>();

const query = props.f7route.query;
const pageTypeAndMode = getPageTypeNameMode();

const {
    tt,
    getMultiMonthAndDayLongNames,
    getMultiMonthdayShortNames,
    getMultiWeekdayLongNames,
    formatDateTimeToLongDate,
    formatDateTimeToShortDate,
    formatGregorianTextualYearMonthDayToLongDate,
    parseAmountFromLocalizedNumerals,
    formatAmountToLocalizedNumeralsWithCurrency,
    formatCoordinate
} = useI18n();
const { showAlert, showConfirm, showCancelableLoading, showToast, routeBackOnError } = useI18nUIComponents();

const {
    mode,
    isSupportGeoLocation,
    editId,
    addByTemplateId,
    duplicateFromId,
    clientSessionId,
    loading,
    recognizing,
    submitting,
    submitted,
    uploadingPicture,
    geoLocationStatus,
    setGeoLocationByClickMap,
    transaction,
    currentTimezoneOffsetMinutes,
    defaultCurrency,
    firstDayOfWeek,
    imageUploadQualityType,
    allTimezones,
    allVisibleAccounts,
    allVisibleCategorizedAccounts,
    showAccountBalance,
    allCategories,
    allTagsMap,
    firstVisibleAccountId,
    hasVisibleExpenseCategories,
    hasVisibleIncomeCategories,
    hasVisibleTransferCategories,
    canAddTransactionPicture,
    title,
    quickSaveButtonTitle,
    sourceAmountTitle,
    sourceAccountTitle,
    transferInAmountTitle,
    sourceAccountName,
    destinationAccountName,
    sourceAccountCurrency,
    destinationAccountCurrency,
    transactionDisplayTimezone,
    transactionTimezoneTimeDifference,
    geoLocationStatusInfo,
    transactionDescriptionTitle,
    inputEmptyProblemMessage,
    inputIsEmpty,
    setTransactionModel,
    updateTransactionModelFromRecognizedResponse,
    updateTransactionModelByAfterSaveAction,
    updateTransactionTime,
    updateTransactionTimezone,
    swapTransactionData,
    getDisplayAmount,
    getTransactionPictureUrl
} = useTransactionEditPageBase(pageTypeAndMode?.type || TransactionEditPageType.Transaction, pageTypeAndMode?.mode, query['type'] ? parseInt(query['type']) : undefined);

const { frequentEntries, applyFrequentEntry } = useFrequentEntries(() => transaction.value,
    () => !loading.value && pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add);
const { suggestion, applySuggestion } = useCategorySuggestion(() => transaction.value,
    () => pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add);

const isSupportClipboard = !!navigator.clipboard;

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const offlineQueueStore = useOfflineQueueStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTagsStore = useTransactionTagsStore();
const transactionsStore = useTransactionsStore();
const transactionTemplatesStore = useTransactionTemplatesStore();

// Adding and editing a movement use the quick entry; viewing, templates and balance changes keep the form.
const isQuickEntry = computed<boolean>(() => pageTypeAndMode?.type === TransactionEditPageType.Transaction
    && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)
    && transaction.value.type !== TransactionType.ModifyBalance);
const showDetails = ref<boolean>(false);
const quickEntryDate = computed<string>(() => {
    const date = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
    const today = new Date();

    if (date.getGregorianCalendarYear() === today.getFullYear() && date.getGregorianCalendarMonth() === today.getMonth() + 1 && date.getGregorianCalendarDay() === today.getDate()) {
        return tt('Today');
    }

    today.setDate(today.getDate() - 1);

    if (date.getGregorianCalendarYear() === today.getFullYear() && date.getGregorianCalendarMonth() === today.getMonth() + 1 && date.getGregorianCalendarDay() === today.getDate()) {
        return tt('Yesterday');
    }

    return formatDateTimeToShortDate(date);
});

const showMoreDetails = ref<boolean>(false);
const quickEntryTags = computed<string>(() => {
    const ids = transaction.value.tagIds ?? [];

    if (ids.length === 1) {
        return allTagsMap.value[ids[0] as string]?.name ?? tt('Tags');
    }

    return ids.length ? tt('format.misc.entryTagCount', { count: ids.length }) : tt('Tags');
});

function accountBalanceText(account: Account): string {
    if (!showAccountBalance.value) {
        return '';
    }

    const balance = getEntryAccountBalance(account);
    const amount = formatAmountToLocalizedNumeralsWithCurrency(balance.amount, account.currency);

    return balance.textKey ? tt(balance.textKey, { amount }) : amount;
}

const goals = ref<GoalResponse[]>([]);
const goalId = ref<string>('');
// A goal without a place takes no value without one, and money spent has none (ADR-0023).
const activeGoals = computed<GoalResponse[]>(() => goals.value.filter(goal => goal.status === 'active'
    && (goal.placeKind !== 'pending' || transaction.value.type !== TransactionType.Expense)));
// The detail screen is read only, so it needs a visible way to correct what is wrong.
const canEdit = computed<boolean>(() => pageTypeAndMode?.type === TransactionEditPageType.Transaction
    && mode.value === TransactionEditPageMode.View && !loading.value && transaction.value.type !== TransactionType.ModifyBalance);

const showGoalSelect = computed<boolean>(() => pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add && transaction.value.type !== TransactionType.ModifyBalance && activeGoals.value.length > 0);

watch(activeGoals, goalsToPick => {
    if (goalId.value && !goalsToPick.some(goal => goal.id === goalId.value)) {
        goalId.value = '';
    }
});

// A failure is a dialog, as a toast would be missed behind the screen that opens next. It is shown once
// the loading is gone, which would otherwise take the dialog with it.
let fiadoWarning = '';
const { marked: fiadoMarked, person: fiadoPerson, available: fiadoAvailable, take: takeFiado, record: recordFiado } = useFiadoMark(() => ({
    eligible: pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add
        && transaction.value.type === TransactionType.Expense,
    accountId: transaction.value.sourceAccountId
}), message => fiadoWarning = message);

function loadGoals(): void {
    services.getAllGoals().then(response => {
        goals.value = response.data?.result ?? [];
    }).catch(() => {
        goals.value = [];
    });
}

function linkTransactionToGoal(savedTransaction: Transaction): void {
    const request = buildTransactionGoalContribution(goalId.value, savedTransaction.id, savedTransaction.sourceAmount);

    if (!request) {
        return;
    }

    services.addGoalContribution(request).then(response => {
        if (!response.data?.success) {
            showToast('The transaction was saved, but it was not linked to the goal');
        }
    }).catch(() => {
        showToast('The transaction was saved, but it was not linked to the goal');
    });
}

const pictureBrowser = useTemplateRef<PhotoBrowser.PhotoBrowser>('pictureBrowser');
const pictureInput = useTemplateRef<HTMLInputElement>('pictureInput');

const loadingError = ref<unknown | null>(null);
const removingPictureId = ref<string | null>(null);
const pastedText = ref<string>('');
const showTimeInDefaultTimezone = ref<boolean>(false);
const showQuickSavePopover = ref<boolean>(false);
const showTimezonePopup = ref<boolean>(false);
const showGeoLocationActionSheet = ref<boolean>(false);
const showMoreActionSheet = ref<boolean>(false);
const showSourceAmountSheet = ref<boolean>(false);
const showDestinationAmountSheet = ref<boolean>(false);
const showCategorySheet = ref<boolean>(false);

// Creates a category typed in the picker and selects it (financeapp quick create).
async function onQuickCreateCategory(type: CategoryType.Expense | CategoryType.Income, field: 'expenseCategoryId' | 'incomeCategoryId', event: { name: string, parentValue: unknown }): Promise<void> {
    const all = allCategories.value[type] || [];
    const save = transactionCategoriesStore.saveCategory;

    try {
        if (event.parentValue) {
            const parent = all.find(item => item.id === event.parentValue);

            if (parent) {
                transaction.value[field] = await quickCreateSubCategory(save, type, parent, event.name);
            }
        } else {
            transaction.value[field] = await quickCreatePrimaryCategory(save, type, all, event.name);
        }
    } catch (error) {
        showToast((error as { message?: string }).message ?? 'Unable to add category');
    }
}
const showSourceAccountSheet = ref<boolean>(false);
const showDestinationAccountSheet = ref<boolean>(false);
const showTransactionDateTimeSheet = ref<boolean>(false);
const showTransactionScheduledFrequencySheet = ref<boolean>(false);
const showScheduledStartDateSheet = ref<boolean>(false);
const showScheduledEndDateSheet = ref<boolean>(false);
const showGeoLocationMapSheet = ref<boolean>(false);
const showTransactionTagSheet = ref<boolean>(false);
const showTransactionPictures = ref<boolean>(pageTypeAndMode?.type === TransactionEditPageType.Transaction
    && (pageTypeAndMode?.mode === TransactionEditPageMode.Add || pageTypeAndMode?.mode === TransactionEditPageMode.Edit)
    && settingsStore.appSettings.alwaysShowTransactionPicturesInMobileTransactionEditPage);
const showAITextRecognitionSheet = ref<boolean>(false);

const quickSaveButtonStyleType = computed<number>(() => settingsStore.appSettings.quickSaveButtonStyleInMobileTransactionListPage);
const quickSaveButtonFloatingPosition = computed<string>(() => {
    switch (settingsStore.appSettings.quickSaveButtonStyleInMobileTransactionListPage) {
        case TransactionQuickSaveButtonStyle.BottomLeftFloating.type:
            return 'left-bottom';
        case TransactionQuickSaveButtonStyle.BottomCenterFloating.type:
            return 'center-bottom';
        case TransactionQuickSaveButtonStyle.BottomRightFloating.type:
            return 'right-bottom';
        default:
            return 'right-bottom';
    }
});

const sourceAmountClass = computed<Record<string, boolean>>(() => {
    const classes: Record<string, boolean> = {
        'readonly': mode.value === TransactionEditPageMode.View,
        'text-expense': transaction.value.type === TransactionType.Expense,
        'text-income': transaction.value.type === TransactionType.Income,
        'text-color-primary': transaction.value.type === TransactionType.Transfer
    };

    classes[getFontClassByAmount(transaction.value.sourceAmount)] = true;

    return classes;
});

const destinationAmountClass = computed<Record<string, boolean>>(() => {
    const classes: Record<string, boolean> = {
        'readonly': mode.value === TransactionEditPageMode.View
    };

    classes[getFontClassByAmount(transaction.value.destinationAmount)] = true;

    return classes;
});

const transactionDisplayDate = computed<string>(() => {
    if (mode.value !== TransactionEditPageMode.View || !showTimeInDefaultTimezone.value) {
        const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
        return formatDateTimeToLongDate(dateTime);
    }

    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, getTimezoneOffsetMinutes(transaction.value.time));
    return formatDateTimeToLongDate(dateTime);
});

const transactionDisplayTimezoneName = computed<string>(() => {
    for (const timezone of allTimezones.value) {
        if (timezone.name === transaction.value.timeZone) {
            return timezone.displayName;
        }
    }

    return '';
});

const transactionPictures = computed<Record<string, string | undefined>[]>(() => {
    const thumbs: Record<string, string | undefined>[] = [];

    if (!transaction.value.pictures || !transaction.value.pictures.length) {
        return thumbs;
    }

    for (const picture of transaction.value.pictures) {
        thumbs.push({
            url: getTransactionPictureUrl(picture)
        });
    }

    return thumbs;
});

const transactionThumbs = computed<(string | undefined)[]>(() => {
    const thumbs: (string | undefined)[] = [];

    if (!transaction.value.pictures || !transaction.value.pictures.length) {
        return thumbs;
    }

    for (const picture of transaction.value.pictures) {
        thumbs.push(getTransactionPictureUrl(picture));
    }

    return thumbs;
});

const transactionDisplayScheduledFrequency = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Disabled.type) {
        return tt('Disabled');
    }

    const items = (template.scheduledFrequency || '').split(',');
    const scheduledFrequencyValues: number[] = [];

    for (const item of items) {
        if (item) {
            scheduledFrequencyValues.push(parseInt(item));
        }
    }

    if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Daily.type) {
        return tt('Daily');
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.EveryNDays.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyNDays', {
                n: scheduledFrequencyValues[0]
            });
        } else {
            return tt('Every N Days');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Weekly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfWeek', {
                days: getMultiWeekdayLongNames(scheduledFrequencyValues, firstDayOfWeek.value)
            });
        } else {
            return tt('Weekly');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Monthly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfMonth', {
                days: getMultiMonthdayShortNames(scheduledFrequencyValues)
            });
        } else {
            return tt('Monthly');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Yearly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfYear', {
                days: getMultiMonthAndDayLongNames(scheduledFrequencyValues)
            });
        } else {
            return tt('Yearly');
        }
    } else {
        return '';
    }
});

const transactionDisplayScheduledStartDate = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledStartDate) {
        return formatGregorianTextualYearMonthDayToLongDate(template.scheduledStartDate);
    } else {
        return tt('No limit');
    }
});

const transactionDisplayScheduledEndDate = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledEndDate) {
        return formatGregorianTextualYearMonthDayToLongDate(template.scheduledEndDate);
    } else {
        return tt('No limit');
    }
});

function getPageTypeNameMode(): { type: TransactionEditPageType, mode: TransactionEditPageMode } | null {
    if (props.f7route.path === '/transaction/add') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.Add
        };
    } else if (props.f7route.path === '/transaction/edit') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.Edit
        };
    } else if (props.f7route.path === '/transaction/detail') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.View
        };
    } else if (props.f7route.path === '/template/add') {
        return {
            type: TransactionEditPageType.Template,
            mode: TransactionEditPageMode.Add
        };
    } else if (props.f7route.path === '/template/edit') {
        return {
            type: TransactionEditPageType.Template,
            mode: TransactionEditPageMode.Edit
        };
    } else {
        return null;
    }
}

function getFontClassByAmount(amount: number): string {
    if (amount >= 10000000000 || amount <= -10000000000) {
        return 'ebk-extra-small-amount';
    } if (amount >= 100000000 || amount <= -100000000) {
        return 'ebk-small-amount';
    } else if (amount >= 1000000 || amount <= -1000000) {
        return 'ebk-normal-amount';
    } else {
        return 'ebk-large-amount';
    }
}

function getQueryTransactionOptions(): SetTransactionOptions {
    return {
        time: query['time'] ? parseInt(query['time']) : undefined,
        type: query['type'] ? parseInt(query['type']) : 0,
        categoryId: query['categoryId'],
        accountId: query['accountId'],
        destinationAccountId: query['destinationAccountId'],
        amount: query['amount'] ? parseInt(query['amount']) : undefined,
        destinationAmount: query['destinationAmount'] ? parseInt(query['destinationAmount']) : undefined,
        tagIds: query['tagIds'],
        comment: query['comment']
    };
}

function init(): void {
    if (!pageTypeAndMode) {
        showToast('Parameter Invalid');
        loadingError.value = 'Parameter Invalid';
        return;
    }

    loading.value = true;

    if (pageTypeAndMode.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add) {
        loadGoals();
    }

    const promises: Promise<unknown>[] = [
        accountsStore.loadAllAccounts({ force: false }),
        transactionCategoriesStore.loadAllCategories({ force: false }),
        transactionTagsStore.loadAllTags({ force: false }),
        transactionTemplatesStore.loadAllNormalTemplates({ force: false })
    ];

    if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
        if (query['id']) {
            if (mode.value === TransactionEditPageMode.Edit) {
                editId.value = query['id'];
            } else if (mode.value === TransactionEditPageMode.Add) {
                duplicateFromId.value = query['id'];
            }

            promises.push(transactionsStore.getTransaction({ transactionId: query['id'], withPictures: mode.value !== TransactionEditPageMode.Add }));
        }
    } else if (pageTypeAndMode.type === TransactionEditPageType.Template) {
        const template = TransactionTemplate.createNewTransactionTemplate(transaction.value);
        template.name = '';

        if (query['templateType']) {
            template.templateType = parseInt(query['templateType']);
        }

        if (template.templateType === TemplateType.Schedule.type) {
            template.scheduledFrequencyType = ScheduledTemplateFrequencyType.Disabled.type;
            template.scheduledFrequency = '';
        }

        transaction.value = template;

        if (query['id']) {
            if (mode.value === TransactionEditPageMode.Edit) {
                editId.value = query['id'];
            }

            promises.push(transactionTemplatesStore.getTemplate({ templateId: query['id'] }));
        }
    }

    const initOptions = getQueryTransactionOptions();

    if (initOptions.type &&
        initOptions.type >= TransactionType.Income &&
        initOptions.type <= TransactionType.Transfer) {
        transaction.value.type = initOptions.type;
    } else if (initOptions.type === TransactionType.ModifyBalance &&
        pageTypeAndMode.type === TransactionEditPageType.Transaction &&
        mode.value === TransactionEditPageMode.View) {
        transaction.value.type = initOptions.type;
    }

    if (mode.value === TransactionEditPageMode.Add) {
        clientSessionId.value = generateRandomUUID();
    }

    Promise.all(promises).then(function (responses) {
        if (query['id'] && !responses[4]) {
            if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
                showToast('Unable to retrieve transaction');
                loadingError.value = 'Unable to retrieve transaction';
            } else if (pageTypeAndMode.type === TransactionEditPageType.Template) {
                showToast('Unable to retrieve template');
                loadingError.value = 'Unable to retrieve template';
            }

            return;
        }

        let fromTransaction: Transaction | TransactionTemplate | null = null;

        if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
            if (query['id'] && responses[4] instanceof Transaction) {
                fromTransaction = responses[4];
            } else if (query['templateId'] && transactionTemplatesStore.allNormalTransactionTemplatesMap) {
                fromTransaction = (transactionTemplatesStore.allNormalTransactionTemplatesMap as Record<string, TransactionTemplate>)[query['templateId']] ?? null;

                if (fromTransaction) {
                    addByTemplateId.value = fromTransaction.id;
                }
            } else if (query['noTransactionDraft'] !== 'true' && (settingsStore.appSettings.autoSaveTransactionDraft === 'enabled' || settingsStore.appSettings.autoSaveTransactionDraft === 'confirmation') && transactionsStore.transactionDraft) {
                fromTransaction = Transaction.ofDraft(transactionsStore.transactionDraft);
            }
        } else if (pageTypeAndMode.type === TransactionEditPageType.Template && responses[4] instanceof TransactionTemplate) {
            if (query['id']) {
                fromTransaction = responses[4];
            }
        }

        setTransactionModel(
            fromTransaction,
            initOptions,
            pageTypeAndMode.type === TransactionEditPageType.Transaction && (mode.value === TransactionEditPageMode.Edit || mode.value === TransactionEditPageMode.View)
        );

        // Nothing is chosen for the person, so that an entry is not saved in the wrong category.
        if (isQuickEntry.value && mode.value === TransactionEditPageMode.Add && !fromTransaction && !query['categoryId'] && !props.autoRecognizeClipboardText) {
            transaction.value.expenseCategoryId = '';
            transaction.value.incomeCategoryId = '';
        }

        if (pageTypeAndMode.type === TransactionEditPageType.Transaction && query['id'] && responses[4] instanceof Transaction) {
            if (fromTransaction && query['withTime'] && query['withTime'] === 'true') {
                transaction.value.time = fromTransaction.time;
                transaction.value.timeZone = fromTransaction.timeZone;
                transaction.value.utcOffset = fromTransaction.utcOffset;
            }

            if (fromTransaction && query['withGeoLocation'] && query['withGeoLocation'] === 'true') {
                transaction.value.setGeoLocation(fromTransaction.geoLocation);
            }
        } else if (pageTypeAndMode.type === TransactionEditPageType.Template && query['id'] && responses[4] instanceof TransactionTemplate) {
            const template = responses[4];
            transaction.value.id = template.id;

            if (!(transaction.value instanceof TransactionTemplate)) {
                transaction.value = TransactionTemplate.createNewTransactionTemplate(transaction.value);
            }

            (transaction.value as TransactionTemplate).fillFrom(template);
        }

        if (props.autoUploadPicture) {
            showTransactionPictures.value = true;
            uploadPicture(props.autoUploadPicture);
        }

        loading.value = false;

        if (isDefined(props.autoRecognizeClipboardText)) {
            pastedText.value = props.autoRecognizeClipboardText;

            if (pastedText.value && !settingsStore.appSettings.alwaysRequireConfirmationOfClipboardContentBeforeSubmission) {
                recognizeText(pastedText.value);
            } else {
                showAITextRecognitionSheet.value = true;
            }
        }
    }).catch(error => {
        logger.error('failed to load essential data for editing transaction', error);

        if (error.processed) {
            loading.value = false;
        } else {
            loadingError.value = error;
            showToast(error.message || error);
        }
    });
}

function save(afterAction: AfterSaveAction): void {
    const router = props.f7router;

    if (mode.value === TransactionEditPageMode.View) {
        return;
    }

    const problemMessage = inputEmptyProblemMessage.value;

    if (problemMessage) {
        showAlert(problemMessage);
        return;
    }

    if (pageTypeAndMode?.type === TransactionEditPageType.Transaction && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)) {
        const doSubmit = function () {
            submitting.value = true;
            showLoading(() => submitting.value);

            transactionsStore.saveTransaction({
                transaction: transaction.value as Transaction,
                defaultCurrency: defaultCurrency.value,
                isEdit: mode.value === TransactionEditPageMode.Edit,
                clientSessionId: clientSessionId.value
            }).then(savedTransaction => {
                // from here on the entry exists: leaving the form must not keep it as a draft
                submitted.value = true;
                const fiado = takeFiado();

                if (!fiado) {
                    return savedTransaction;
                }

                if (offlineQueueStore.isQueued(savedTransaction)) {
                    fiadoWarning = 'fiadoMark.failed';
                    return savedTransaction;
                }

                return recordFiado(fiado, { sourceTransactionId: savedTransaction.id }, savedTransaction.sourceAmount, savedTransaction.comment)
                    .then(() => savedTransaction);
            }).then(savedTransaction => {
                submitting.value = false;
                const addedMessage = offlineQueueStore.isQueued(savedTransaction) ? 'Saved on this device. It will be sent when the connection is back' : 'You have added a new transaction';
                hideLoading();

                // true: the celebration tells it was saved, so the page does not say it again
                let announced = false;

                if (mode.value === TransactionEditPageMode.Add) {
                    const isStaying = afterAction === AfterSaveAction.StayWithNewTransaction || afterAction === AfterSaveAction.StayWithCurrentTransaction;

                    announced = announceTransactionSaved({
                        transaction: savedTransaction,
                        queued: offlineQueueStore.isQueued(savedTransaction),
                        goalId: goalId.value,
                        onAddAnother: !isStaying && isQuickEntry.value ? () => addAnother(savedTransaction) : undefined
                    });

                    if (offlineQueueStore.isQueued(savedTransaction)) {
                        offlineQueueStore.linkGoalLater(savedTransaction, goalId.value);
                    } else {
                        linkTransactionToGoal(savedTransaction);
                    }

                    goalId.value = '';
                }

                if (mode.value === TransactionEditPageMode.Add && query['noTransactionDraft'] !== 'true' && !addByTemplateId.value && !duplicateFromId.value) {
                    transactionsStore.clearTransactionDraft();
                }

                if (mode.value === TransactionEditPageMode.Add && (afterAction === AfterSaveAction.StayWithNewTransaction || afterAction === AfterSaveAction.StayWithCurrentTransaction)) {
                    if (!announced) {
                        showToast(addedMessage);
                    }

                    updateTransactionModelByAfterSaveAction(afterAction, getQueryTransactionOptions());
                    clientSessionId.value = generateRandomUUID();
                } else {
                    if (mode.value === TransactionEditPageMode.Add && isQuickEntry.value && !announced) {
                        showSavedToast(offlineQueueStore.isQueued(savedTransaction) ? addedMessage : savedMessage(savedTransaction.type), savedTransaction);
                    } else if (mode.value === TransactionEditPageMode.Add && !announced) {
                        showToast(addedMessage);
                    } else if (mode.value === TransactionEditPageMode.Edit) {
                        showToast('You have saved this transaction');
                    }

                    router.back();
                }

                if (fiadoWarning) {
                    showAlert(fiadoWarning);
                    fiadoWarning = '';
                }
            }).catch(error => {
                submitting.value = false;
                hideLoading();

                if (error.error && (error.error.errorCode === KnownErrorCode.TransactionCannotCreateInThisTime || error.error.errorCode === KnownErrorCode.TransactionCannotModifyInThisTime)) {
                    showConfirm('You have set this time range to prevent editing transactions. Would you like to change the editable transaction range to All?', () => {
                        submitting.value = true;
                        showLoading(() => submitting.value);

                        userStore.updateUserTransactionEditScope({
                            transactionEditScope: TransactionEditScopeType.All.type
                        }).then(() => {
                            submitting.value = false;
                            hideLoading();

                            showToast('Your editable transaction range has been set to All');
                        }).catch(error => {
                            submitting.value = false;
                            hideLoading();

                            if (!error.processed) {
                                showToast(error.message || error);
                            }
                        });
                    });
                } else if (!error.processed) {
                    showToast(error.message || error);
                }
            });
        };

        if (transaction.value.sourceAmount === 0) {
            showConfirm('Are you sure you want to save this transaction with a zero amount?', () => {
                doSubmit();
            });
        } else {
            doSubmit();
        }
    } else if (pageTypeAndMode?.type === TransactionEditPageType.Template && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)) {
        submitting.value = true;
        showLoading(() => submitting.value);

        transactionTemplatesStore.saveTemplateContent({
            template: transaction.value as TransactionTemplate,
            isEdit: mode.value === TransactionEditPageMode.Edit,
            clientSessionId: clientSessionId.value
        }).then(() => {
            submitting.value = false;
            submitted.value = true;
            hideLoading();

            if (mode.value === TransactionEditPageMode.Add) {
                showToast('You have added a new template');
            } else if (mode.value === TransactionEditPageMode.Edit) {
                showToast('You have saved this template');
            }

            router.back();
        }).catch(error => {
            submitting.value = false;
            hideLoading();

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }
}

function savedMessage(type: TransactionType): string {
    if (type === TransactionType.Expense) {
        return 'Expense saved';
    }

    return type === TransactionType.Income ? 'Income saved' : 'Transfer saved';
}

function addAnother(saved: Transaction): void {
    f7.views.main.router.navigate(getNextEntryUrl(saved.time, saved.utcOffset, getCurrentUnixTime()));
}

function showSavedToast(message: string, saved: Transaction): void {
    f7.toast.create({
        text: tt(message),
        position: 'center',
        closeTimeout: 2500,
        closeButton: true,
        closeButtonText: tt('Add another'),
        cssClass: 'quick-entry-toast',
        on: {
            closeButtonClick: () => addAnother(saved)
        }
    }).open();
}

function quickSave(): void {
    if (mode.value === TransactionEditPageMode.View) {
        return;
    }

    if (pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add) {
        const quickAddActionType = settingsStore.appSettings.quickAddButtonActionInMobileTransactionEditPage;

        if (quickAddActionType === TransactionQuickAddButtonActionType.OpenMenu.type) {
            showQuickSavePopover.value = true;
            return;
        } else if (quickAddActionType === TransactionQuickAddButtonActionType.SaveAndAddNewTransaction.type) {
            save(AfterSaveAction.StayWithNewTransaction);
            return;
        } else if (quickAddActionType === TransactionQuickAddButtonActionType.SaveAndKeepCurrentData.type) {
            save(AfterSaveAction.StayWithCurrentTransaction);
            return;
        }
    }

    save(AfterSaveAction.GoBack);
}

function recognizeText(text: string): void {
    if (recognizing.value || loading.value || submitting.value) {
        return;
    }

    if (!text || !text.trim()) {
        return;
    }

    recognizing.value = true;
    showCancelableLoading('Recognizing', 'AI can make mistakes. Check important info.');

    transactionsStore.recognizeTransactionText({ text }).then(response => {
        updateTransactionModelFromRecognizedResponse(response);
        closeAllDialog();
        recognizing.value = false;
    }).catch(error => {
        closeAllDialog();
        recognizing.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function recognizeFromClipboard(): void {
    if (recognizing.value || loading.value || submitting.value) {
        return;
    }

    pastedText.value = '';

    if (isSupportClipboard && !isiOS()) {
        navigator.clipboard.readText().then(text => {
            pastedText.value = text && text.trim() ? text.trim() : '';

            if (pastedText.value && !settingsStore.appSettings.alwaysRequireConfirmationOfClipboardContentBeforeSubmission) {
                recognizeText(pastedText.value);
            } else {
                showAITextRecognitionSheet.value = true;
            }
        }).catch(error => {
            logger.error('failed to read clipboard', error);
            showAITextRecognitionSheet.value = true;
        });
    } else {
        showAITextRecognitionSheet.value = true;
    }
}

function pasteAmount(type: 'sourceAmount' | 'destinationAmount'): void {
    if (mode.value === TransactionEditPageMode.View || !isSupportClipboard) {
        return;
    }

    navigator.clipboard.readText().then(text => {
        if (!text) {
            return;
        }

        const parsedAmount = parseAmountFromLocalizedNumerals(text);

        if (Number.isNaN(parsedAmount) || !Number.isFinite(parsedAmount)) {
            showToast('Cannot parse amount from clipboard');
            return;
        }

        if (parsedAmount < TRANSACTION_MIN_AMOUNT || parsedAmount > TRANSACTION_MAX_AMOUNT) {
            showToast('Numeric Overflow');
            return;
        }

        if (type === 'sourceAmount') {
            transaction.value.sourceAmount = parsedAmount;
        } else if (type === 'destinationAmount') {
            transaction.value.destinationAmount = parsedAmount;
        }
    }).catch(error => {
        logger.error('failed to read clipboard text', error);
        showToast('Unable to read clipboard text');
    });
}

function updateGeoLocation(forceUpdate: boolean): void {
    if (!isSupportGeoLocation) {
        logger.warn('this browser does not support geo location');

        if (forceUpdate) {
            showToast('Unable to retrieve current position');
        }
        return;
    }

    navigator.geolocation.getCurrentPosition(function (position) {
        if (!position || !position.coords) {
            logger.error('current position is null');
            geoLocationStatus.value = GeoLocationStatus.Error;

            if (forceUpdate) {
                showToast('Unable to retrieve current position');
            }

            return;
        }

        geoLocationStatus.value = GeoLocationStatus.Success;

        transaction.value.setLatitudeAndLongitude(position.coords.latitude, position.coords.longitude);
    }, function (err) {
        logger.error('cannot retrieve current position', err);
        geoLocationStatus.value = GeoLocationStatus.Error;

        if (forceUpdate) {
            showToast('Unable to retrieve current position');
        }
    });

    geoLocationStatus.value = GeoLocationStatus.Getting;
}

function clearGeoLocation(): void {
    geoLocationStatus.value = null;
    transaction.value.removeGeoLocation();
}

function showDateTimeDialog(): void {
    if (mode.value === TransactionEditPageMode.View) {
        showTimeInDefaultTimezone.value = !showTimeInDefaultTimezone.value;
    } else {
        showTransactionDateTimeSheet.value = true;
    }
}

// The quick entry keeps this field inside the closed "Details" panel, so open the panel on it.
function showPicturesField(): void {
    showTransactionPictures.value = true;

    if (isQuickEntry.value) {
        showDetails.value = true;
    }

    nextTick(() => document.querySelector('.page-current .transaction-pictures-item')?.scrollIntoView({ block: 'nearest' }));
}

function showOpenPictureDialog(): void {
    if (!canAddTransactionPicture.value || submitting.value) {
        return;
    }

    pictureInput.value?.click();
}

function uploadPicture(file: File): void {
    if (!file) {
        return;
    }

    uploadingPicture.value = true;
    submitting.value = true;

    compressJpgImageByQuality(file, imageUploadQualityType.value).then(blob => {
        return transactionsStore.uploadTransactionPicture({
            pictureFile: KnownFileType.JPG.createFileFromBlob(blob, "image")
        });
    }).then(response => {
        transaction.value.addPicture(response);
        uploadingPicture.value = false;
        submitting.value = false;
    }).catch(error => {
        uploadingPicture.value = false;
        submitting.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function viewOrRemovePicture(pictureInfo: TransactionPictureInfoBasicResponse): void {
    if (mode.value !== TransactionEditPageMode.Add && mode.value !== TransactionEditPageMode.Edit && transaction.value.pictures && transaction.value.pictures.length) {
        pictureBrowser.value?.open();
        return;
    }

    showConfirm('Are you sure you want to remove this transaction picture?', () => {
        removingPictureId.value = pictureInfo.pictureId;
        submitting.value = true;

        transactionsStore.removeUnusedTransactionPicture({ pictureInfo }).then(response => {
            if (response) {
                transaction.value.removePicture(pictureInfo);
            }

            removingPictureId.value = '';
            submitting.value = false;
        }).catch(error => {
            if (error.error && error.error.errorCode === KnownErrorCode.TransactionPictureNotFound) {
                transaction.value.removePicture(pictureInfo);
            } else if (!error.processed) {
                showToast(error.message || error);
            }

            removingPictureId.value = '';
            submitting.value = false;
        });
    });
}

function edit(): void {
    props.f7router.navigate(`/transaction/edit?id=${transaction.value.id}&type=${transaction.value.type}`, { reloadCurrent: true });
}

function duplicate(withTime?: boolean, withGeoLocation?: boolean): void {
    props.f7router.navigate(`/transaction/add?id=${transaction.value.id}&type=${transaction.value.type}&withTime=${withTime ?? false}&withGeoLocation=${withGeoLocation ?? false}`);
}

function onUploadPicture(event: Event): void {
    if (!event || !event.target) {
        return;
    }

    const el = event.target as HTMLInputElement;

    if (!el.files || !el.files.length || !el.files[0]) {
        return;
    }

    const pictureFile = el.files[0] as File;

    el.value = '';
    uploadPicture(pictureFile);
}

function onPageAfterIn(): void {
    routeBackOnError(props.f7router, loadingError);

    if (settingsStore.appSettings.autoGetCurrentGeoLocation && mode.value === TransactionEditPageMode.Add
        && !geoLocationStatus.value && !transaction.value.geoLocation) {
        updateGeoLocation(false);
    }
}

function onPageBeforeOut(): void {
    if (submitted.value || pageTypeAndMode?.type !== TransactionEditPageType.Transaction || mode.value !== TransactionEditPageMode.Add || query['noTransactionDraft'] === 'true' || addByTemplateId.value || duplicateFromId.value) {
        return;
    }

    const initAmount: number | undefined = query['amount'] ? parseInt(query['amount']) : undefined;

    if (settingsStore.appSettings.autoSaveTransactionDraft === 'confirmation') {
        if (transactionsStore.isTransactionDraftModified(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value)) {
            showConfirm('Do you want to save this transaction draft?', () => {
                transactionsStore.saveTransactionDraft(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value);
            }, () => {
                transactionsStore.clearTransactionDraft();
            });
        } else {
            transactionsStore.clearTransactionDraft();
        }
    } else if (settingsStore.appSettings.autoSaveTransactionDraft === 'enabled') {
        transactionsStore.saveTransactionDraft(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value);
    }
}

init();
</script>

<style>
.transaction-edit-datetime .item-title {
    width: 100%;
}

.category-separate-icon.icon {
    margin-inline-start: 5px;
    margin-inline-end: 5px;
    font-size: var(--ebk-category-separate-icon-font-size);
    line-height: 16px;
    color: var(--f7-color-gray-tint);
}

.transaction-edit-amount {
    line-height: 53px;
}

.transaction-edit-amount .item-title {
    font-weight: bolder;
}

.transaction-edit-amount .item-header {
    padding-top: calc(var(--f7-typography-padding) / 2);
}

.transaction-edit-timezone-name {
    padding-inline-start: 4px;
}

.transaction-edit-tag {
    --f7-chip-bg-color: var(--ebk-transaction-tag-chip-bg-color);
    margin-inline-end: 4px;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
}

.chip.transaction-edit-tag .chip-media+.chip-label {
    margin-inline-start: 0;
}

.chip.transaction-edit-tag .chip-media i.icon {
    font-size: calc(var(--f7-chip-media-size) - 12px);
    height: calc(var(--f7-chip-media-size) - 12px);
}

.transaction-pictures {
    height: var(--ebk-transaction-picture-size);
}

.transaction-pictures .transaction-picture-container {
    width: var(--ebk-transaction-picture-size);
    height: var(--ebk-transaction-picture-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture {
    width: 100%;
    height: 100%;
}

.transaction-pictures .transaction-picture-container .transaction-picture .transaction-picture-control-backdrop {
    width: 100%;
    height: 100%;
    position: absolute;
    z-index: 10;
    background-color: rgba(0, 0, 0, 0.4);
    border-radius: 8px;
}

.transaction-pictures .transaction-picture-container .transaction-picture .picture-control-icon {
    z-index: 15;
    font-size: var(--ebk-transaction-picture-add-icon-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture .picture-remove-icon {
    background-color: transparent;
    color: rgba(255, 255, 255, 0.8);
    font-size: var(--ebk-transaction-picture-remove-icon-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture img {
    object-fit: cover;
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    border-radius: 8px;
}

.transaction-pictures .transaction-picture-add {
    width: calc(var(--ebk-transaction-picture-size) - 2px);
    height: calc(var(--ebk-transaction-picture-size) - 4px);
    border: 2px dashed #ccc;
    border-radius: 8px;
}

/* The quick entry fills the screen; only its upper part scrolls. */
.quick-entry-page > .page-content {
    display: flex;
    flex-direction: column;
}

.quick-entry-page .list.quick-details {
    display: none;
}

.quick-entry-page .list.quick-details.quick-details-open {
    display: block;
    position: fixed;
    inset-inline: 0;
    bottom: 0;
    max-height: 75%;
    margin: 0;
    overflow-y: auto;
    border-radius: 20px 20px 0 0;
    padding-bottom: var(--f7-safe-area-bottom);
    background: var(--f7-page-bg-color);
    z-index: 1100;
}

/* In the panel, what is used comes first; time zone and location wait behind "More". */
.quick-details > ul {
    display: flex;
    flex-direction: column;
}

.quick-details .quick-details-header { order: 1; }
.quick-details .quick-order-category { order: 2; }
.quick-details .quick-order-time { order: 3; }
.quick-details .quick-order-tags { order: 4; }
.quick-details .quick-order-goal { order: 5; }
.quick-details .quick-order-pictures { order: 6; }
.quick-details .quick-details-toggle { order: 7; }
.quick-details .quick-advanced { order: 8; }

.quick-details:not(.quick-details-more) .quick-advanced {
    display: none;
}

.quick-details-toggle a {
    display: block;
    padding: 14px 16px;
}

.quick-details [data-quick="hidden"] {
    display: none;
}

.quick-details-header {
    display: flex;
    justify-content: space-between;
    padding: 14px 16px 4px;
}

.quick-details-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.4);
    z-index: 1099;
}

.quick-entry-toast .toast-text {
    white-space: nowrap;
}

/* The entry screen rises over the one below it, which stays still, and drops when it closes. Nothing
   here blocks touch, so the keys answer from the first frame. These animations are declared for
   everyone: the router waits for their end, and reduced motion only shortens them. */
.router-transition-ebk-sheet-forward .page-next {
    animation: ebk-sheet-rise 240ms cubic-bezier(0.2, 0.8, 0.2, 1) backwards;
}

.router-transition-ebk-sheet-backward .page-current {
    animation: ebk-sheet-drop 200ms cubic-bezier(0.4, 0, 1, 1) forwards;
}

@keyframes ebk-sheet-rise {
    from {
        transform: translate3d(0, 100%, 0);
    }
}

@keyframes ebk-sheet-drop {
    to {
        transform: translate3d(0, 100%, 0);
    }
}

@media (prefers-reduced-motion: no-preference) {
    :root:not(.ebk-still) .quick-entry-page .list.quick-details.quick-details-open {
        animation: ebk-sheet-rise 240ms cubic-bezier(0.2, 0.8, 0.2, 1) backwards;
    }

    :root:not(.ebk-still) .quick-details-backdrop {
        animation: ebk-backdrop-in 240ms ease-out backwards;
    }
}

@keyframes ebk-backdrop-in {
    from {
        opacity: 0;
    }
}
</style>
