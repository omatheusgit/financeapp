import axios, { type AxiosRequestConfig, type AxiosRequestHeaders, type AxiosResponse } from 'axios';

import type { ApiResponse } from '@/core/api.ts';

import type {
    ApplicationCloudSetting
} from '@/core/setting.ts';
import type {
    VersionInfo
} from '@/core/version.ts';
import {
    TransactionType
} from '@/core/transaction.ts';
import type {
    ScheduledTransactionStatus
} from '@/core/template.ts';
import type {
    ImportFileTypeSupportedAdditionalOptions
} from '@/core/import_transaction.ts';

import {
    BASE_API_URL_PATH,
    BASE_QRCODE_PATH,
    BASE_PROXY_URL_PATH,
    BASE_AMAP_API_PROXY_URL_PATH,
    DEFAULT_API_TIMEOUT,
    DEFAULT_UPLOAD_API_TIMEOUT,
    DEFAULT_EXPORT_API_TIMEOUT,
    DEFAULT_IMPORT_API_TIMEOUT,
    DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT,
    DEFAULT_CLEAR_ALL_TRANSACTIONS_API_TIMEOUT,
    DEFAULT_LLM_API_TIMEOUT,
    GOOGLE_MAP_JAVASCRIPT_URL,
    BAIDU_MAP_JAVASCRIPT_URL,
    AMAP_JAVASCRIPT_URL
} from '@/consts/api.ts';

import type {
    AccountCreateRequest,
    AccountModifyRequest,
    AccountUpdateLastReconciledTimeRequest,
    AccountInfoResponse,
    AccountHideRequest,
    AccountMoveRequest,
    AccountDeleteRequest
} from '@/models/account.ts';
import type {
    AuthResponse,
    RegisterResponse
} from '@/models/auth_response.ts';
import type {
    ExportTransactionDataRequest,
    ClearDataRequest,
    ClearAccountTransactionsRequest,
    DataStatisticsResponse
} from '@/models/data_management.ts';
import type {
    UserCustomExchangeRateUpdateRequest,
    UserCustomExchangeRateDeleteRequest,
    UserCustomExchangeRateUpdateResponse,
    LatestExchangeRateResponse
} from '@/models/exchange_rate.ts';
import type {
    ForgetPasswordRequest
} from '@/models/forget_password.ts';
import type {
    ImportTransactionResponsePageWrapper
} from '@/models/imported_transaction.ts';
import type {
    TransactionCreateRequest,
    TransactionModifyRequest,
    TransactionBatchUpdateCategoryRequest,
    TransactionBatchUpdateAccountRequest,
    TransactionBatchAddTagsRequest,
    TransactionBatchRemoveTagsRequest,
    TransactionBatchClearTagsRequest,
    TransactionMoveBetweenAccountsRequest,
    TransactionDeleteRequest,
    TransactionBatchDeleteRequest,
    TransactionCreateBatchRequest,
    TransactionImportRequest,
    TransactionImportResponse,
    TransactionListByMaxTimeRequest,
    TransactionListInMonthByPageRequest,
    TransactionAllListRequest,
    TransactionInfoResponse,
    TransactionInfoPageWrapperResponse,
    TransactionInfoPageWrapperResponse2,
    TransactionReconciliationStatementRequest,
    TransactionReconciliationStatementResponse,
    TransactionUnreconciledCountRequest,
    TransactionUnreconciledCountResponse,
    TransactionStatisticRequest,
    TransactionStatisticResponse,
    TransactionStatisticTrendsRequest,
    TransactionStatisticTrendsResponseItem,
    TransactionStatisticAssetTrendsRequest,
    TransactionStatisticAssetTrendsResponseItem,
    TransactionAmountsRequestParams,
    TransactionAmountsResponse,
    TransactionDailyAmountsRequest,
    TransactionDailyAmountsResponseItem
} from '@/models/transaction.ts';
import {
    TransactionAmountsRequest
} from '@/models/transaction.ts';
import type {
    TransactionCategoryCreateRequest,
    TransactionCategoryCreateBatchRequest,
    TransactionCategoryModifyRequest,
    TransactionCategoryHideRequest,
    TransactionCategoryMoveRequest,
    TransactionCategoryDeleteRequest,
    TransactionCategoryInfoResponse
} from '@/models/transaction_category.ts';
import type {
    TransactionPictureUnusedDeleteRequest,
    TransactionPictureInfoBasicResponse
} from '@/models/transaction_picture_info.ts';
import type {
    TransactionTagGroupCreateRequest,
    TransactionTagGroupModifyRequest,
    TransactionTagGroupMoveRequest,
    TransactionTagGroupDeleteRequest,
    TransactionTagGroupInfoResponse
} from '@/models/transaction_tag_group.ts';
import type {
    TransactionTagCreateRequest,
    TransactionTagCreateBatchRequest,
    TransactionTagModifyRequest,
    TransactionTagHideRequest,
    TransactionTagMoveRequest,
    TransactionTagDeleteRequest,
    TransactionTagInfoResponse
} from '@/models/transaction_tag.ts';
import type {
    TransactionTemplateCreateRequest,
    TransactionTemplateModifyRequest,
    TransactionTemplateHideRequest,
    TransactionTemplateMoveRequest,
    TransactionTemplateDeleteRequest,
    TransactionTemplateInfoResponse,
    ScheduledTransactionOccurrenceResponse
} from '@/models/transaction_template.ts';
import type {
    InsightsExplorerCreateRequest,
    InsightsExplorerModifyRequest,
    InsightsExplorerHideRequest,
    InsightsExplorerMoveRequest,
    InsightsExplorerDeleteRequest,
    InsightsExplorerInfoResponse,
} from '@/models/explorer.ts';
import type {
    TokenGenerateAPIRequest,
    TokenGenerateMCPRequest,
    TokenRevokeRequest,
    TokenGenerateAPIResponse,
    TokenGenerateMCPResponse,
    TokenRefreshResponse,
    TokenInfoResponse
} from '@/models/token.ts';
import type {
    TwoFactorEnableConfirmRequest,
    TwoFactorEnableResponse,
    TwoFactorEnableConfirmResponse,
    TwoFactorDisableRequest,
    TwoFactorRegenerateRecoveryCodeRequest,
    TwoFactorStatusResponse
} from '@/models/two_factor.ts';
import type {
    UserLoginRequest,
    UserRegisterRequest,
    UserResendVerifyEmailRequest,
    UserProfileResponse,
    UserProfileUpdateRequest,
    UserProfileUpdateResponse
} from '@/models/user.ts';
import type {
    UserExternalAuthUnlinkRequest,
    UserExternalAuthInfoResponse,
    OAuth2LinkRequest
} from '@/models/user_external_auth.ts';
import type {
    OAuth2CallbackLoginRequest
} from '@/models/oauth2.ts';
import type {
    UserApplicationCloudSettingsUpdateRequest
} from '@/models/user_app_cloud_setting.ts';
import type {
    RecognizedTransactionResponse,
    CodingAssistantRequest,
    CodingAssistantResponse
} from '@/models/large_language_model.ts';
import type {
    UserCustomIconInfoResponse,
    UserCustomIconListResponse,
    UserCustomIconMoveRequest,
    UserCustomIconDeleteRequest
} from '@/models/user_custom_icon.ts';
import type {
    ImportPresetInfoResponse,
    ImportPresetCreateRequest,
    ImportPresetModifyRequest,
    ImportPresetMoveRequest,
    ImportPresetDeleteRequest
} from '@/models/import_preset.ts';

import {
    getCurrentToken,
    clearCurrentTokenAndUserInfo
} from './userstate.ts';

import {
    isDefined,
    objectFieldWithValueToArrayItem
} from './common.ts';
import {
    getTimeZone
} from './settings.ts';
import {
    getGoogleMapAPIKey,
    getBaiduMapAK,
    getAmapApplicationKey,
    getExchangeRatesRequestTimeout
} from './server_settings.ts';
import {
    getTimezoneOffsetMinutes,
    getBrowserTimezoneName,
    getCurrentUnixTime
} from './datetime.ts';
import type {
    CurrentBalanceResponse,
    CurrentBalanceSetRequest
} from '@/models/finance_current_balance.ts';
import type {
    InstallmentPlanResponse,
    InstallmentOutlookResponse,
    InstallmentPlanCreateRequest,
    InstallmentGenerateResponse
} from '@/models/finance_installment.ts';
import type {
    ScheduleOverrideResponse,
    ScheduleOverrideCreateRequest
} from '@/models/finance_schedule.ts';
import type {
    GoalResponse,
    GoalSaveRequest,
    GoalWithJarCreateRequest,
    GoalContributionResponse,
    GoalContributionCreateRequest
} from '@/models/finance_goal.ts';
import type { AchievementsResponse, AchievementsSeenResponse } from '@/models/finance_achievement.ts';
import type {
    SavingsBoxResponse,
    SavingsMonthResponse,
    SavingsBoxDetailResponse,
    SavingsBoxSaveRequest,
    SavingsCheckRequest,
    SavingsCheckResponse,
    SavingsConfirmRequest,
    SavingsSuggestionResponse
} from '@/models/finance_savings.ts';
import type {
    EvolutionResponse,
    InvestmentDividendsResponse,
    InvestmentDividendCreateRequest,
    InvestmentDividendModifyRequest,
    InvestmentResponse,
    InvestmentCreateRequest,
    InvestmentModifyRequest,
    InvestmentDeleteRequest,
    InvestmentDepositRequest,
    InvestmentRedeemRequest,
    InvestmentValueRequest,
    InvestmentValueResponse,
    InvestmentNotice,
    InvestmentDismissNoticeRequest
} from '@/models/finance_investment.ts';
import type { MarketResponse, CompareRequest, ComparisonResponse } from '@/models/finance_market.ts';
import type { LoginEventResponse } from '@/models/finance_login_event.ts';
import type {
    CardResponse,
    YearMonthRequest,
    CardSettingsSaveRequest,
    CardSettingsResponse,
    CardSettingsDeleteRequest,
    CardStatementResponse,
    CardStatementListItemResponse,
    CardStatementsRequest,
    CardStatementMarkPaidRequest,
    CardStatementSetTotalRequest,
    CardStatementUnmarkPaidRequest,
    StatementCheckRequest,
    StatementCheckResponse,
    RecurringBillResponse,
    RecurringBillSaveRequest,
    RecurringBillDeleteRequest,
    RecurringBillOccurrenceResponse,
    RecurringBillMarkPaidRequest,
    RecurringBillUnmarkPaidRequest
} from '@/models/finance_bills.ts';
import type { FrequentEntryResponse } from '@/models/finance_suggest.ts';
import type {
    CategoryLimitAverageResponse,
    CategoryLimitResponse,
    CategoryLimitSaveRequest,
    CategoryLimitModifyRequest,
    CategoryLimitDeleteRequest,
    CategoryLimitMonthStatusResponse
} from '@/models/finance_limit.ts';
import type {
    TripResponse,
    TripSummaryResponse,
    TripDetailResponse,
    TripSaveRequest
} from '@/models/finance_trip.ts';
import type { CashBasisResponse } from '@/models/finance_cashbasis.ts';
import type { ThirdPartyPendingResponse } from '@/models/finance_thirdparty.ts';
import type {
    Loan,
    LoanAddRequest,
    LoanModifyRequest,
    LoanPaymentRequest,
    LoanSummaryResponse,
    LoanWriteOffRequest
} from '@/models/finance_loans.ts';
import type { NetWorthResponse } from '@/models/finance_networth.ts';
import type { ProjectionResponse, SafeToSpendResponse, UpcomingResponse } from '@/models/finance_forecast.ts';
import type { ReserveResponse, ReserveSettingsRequest } from '@/models/finance_reserve.ts';
import type { RecurringExpensesResponse } from '@/models/finance_recurring.ts';
import type { DailyInsightsResponse } from '@/models/finance_insights.ts';

import { getBasePath } from './web.ts';
import logger from './logger.ts';
import { createOfflineWriteError, isCurrentlyOffline, trackApiResponseHeaders } from './offline.ts';

interface ApiRequestConfig extends AxiosRequestConfig {
    readonly headers: AxiosRequestHeaders;
    readonly noAuth?: boolean;
    readonly ignoreBlocked?: boolean;
    readonly ignoreError?: boolean;
    readonly timeout?: number;
    readonly cancelableUuid?: string;
}

export type ApiResponsePromise<T> = Promise<AxiosResponse<ApiResponse<T>>>;

let refreshingTokenPromise: ApiResponsePromise<TokenRefreshResponse> | null = null;
const blockedRequests: ((token: string | null) => void)[] = [];
const cancelableRequests: Record<string, boolean> = {};

axios.defaults.baseURL = getBasePath() + BASE_API_URL_PATH;
axios.defaults.timeout = DEFAULT_API_TIMEOUT;
axios.interceptors.request.use((config: ApiRequestConfig) => {
    // Writes fail fast offline. The store keeps new transactions to send later (stores/offlineQueue.ts).
    if (isCurrentlyOffline() && config.method && config.method.toLowerCase() !== 'get') {
        return Promise.reject(createOfflineWriteError());
    }

    const token = getCurrentToken();

    if (token && !config.noAuth) {
        config.headers.Authorization = `Bearer ${token}`;
    }

    config.headers['X-Timezone-Offset'] = getTimezoneOffsetMinutes(getCurrentUnixTime());

    let timezoneName = getTimeZone();

    if (!timezoneName || timezoneName.trim().length < 1) {
        timezoneName = getBrowserTimezoneName();
    }

    config.headers['X-Timezone-Name'] = timezoneName;

    if (refreshingTokenPromise && !config.ignoreBlocked) {
        return new Promise(resolve => {
            blockedRequests.push(newToken => {
                if (newToken && !config.noAuth) {
                    config.headers.Authorization = `Bearer ${newToken}`;
                }

                resolve(config);
            });
        });
    }

    return config;
}, error => {
    return Promise.reject(error);
});

axios.interceptors.response.use(response => {
    if (response.config.method && response.config.method.toLowerCase() === 'get') {
        trackApiResponseHeaders(response.headers as Record<string, unknown>);
    }

    if ('cancelableUuid' in response.config && response.config.cancelableUuid && cancelableRequests[response.config.cancelableUuid as string]) {
        logger.debug('Response canceled by user request, url: ' + response.config.url + ', cancelableUuid: ' + response.config.cancelableUuid);
        delete cancelableRequests[response.config.cancelableUuid as string];
        return Promise.reject({ canceled: true });
    }

    return response;
}, error => {
    if (error.response && 'cancelableUuid' in error.response.config && error.response.config.cancelableUuid && cancelableRequests[error.response.config.cancelableUuid]) {
        logger.debug('Response canceled by user request, url: ' + error.response.config.url + ', cancelableUuid: ' + error.response.config.cancelableUuid);
        delete cancelableRequests[error.response.config.cancelableUuid];
        return Promise.reject({ canceled: true });
    }

    if (error.response && !error.response.config.ignoreError && error.response.data && error.response.data.errorCode) {
        const errorCode = error.response.data.errorCode;

        if (errorCode === 202001 // unauthorized access
            || errorCode === 202002 // current token is invalid
            || errorCode === 202003 // current token is expired
            || errorCode === 202004 // current token type is invalid
            || errorCode === 202005 // current token requires two-factor authorization
            || errorCode === 202006 // current token does not require two-factor authorization
            || errorCode === 202012 // token is empty
        ) {
            clearCurrentTokenAndUserInfo(false);
            location.reload();
            return Promise.reject({ processed: true });
        }
    }

    return Promise.reject(error);
});

// Idempotency-Key header (issue #175): 8-64 characters of letters, digits, '_' or '-'; anything else is not sent
function idempotencyHeaders(key?: string): { headers?: Record<string, string> } {
    if (key && /^[A-Za-z0-9_-]{8,64}$/.test(key)) {
        return { headers: { 'Idempotency-Key': key } };
    }

    return {};
}

export default {
    setLocale: (locale: string) => {
        axios.defaults.headers.common['Accept-Language'] = locale;
    },
    authorize: (data: UserLoginRequest): ApiResponsePromise<AuthResponse> => {
        return axios.post<ApiResponse<AuthResponse>>('authorize.json', data);
    },
    authorize2FA: ({ passcode, token }: { passcode: string, token: string }): ApiResponsePromise<AuthResponse> => {
        return axios.post<ApiResponse<AuthResponse>>('2fa/authorize.json', {
            passcode: passcode
        }, {
            noAuth: true,
            headers: {
                Authorization: `Bearer ${token}`
            }
        } as ApiRequestConfig);
    },
    authorize2FAByBackupCode: ({ recoveryCode, token }: { recoveryCode: string, token: string }): ApiResponsePromise<AuthResponse> => {
        return axios.post<ApiResponse<AuthResponse>>('2fa/recovery.json', {
            recoveryCode: recoveryCode
        }, {
            noAuth: true,
            headers: {
                Authorization: `Bearer ${token}`
            }
        } as ApiRequestConfig);
    },
    authorizeOAuth2: ({ password, passcode, callbackToken }: { password?: string, passcode?: string, callbackToken: string }): ApiResponsePromise<AuthResponse> => {
        const req: OAuth2CallbackLoginRequest = {
            password,
            passcode,
            token: getCurrentToken() || undefined
        };

        return axios.post<ApiResponse<AuthResponse>>('oauth2/authorize.json', req, {
            noAuth: true,
            headers: {
                Authorization: `Bearer ${callbackToken}`
            }
        } as ApiRequestConfig);
    },
    register: (req: UserRegisterRequest): ApiResponsePromise<RegisterResponse> => {
        return axios.post<ApiResponse<RegisterResponse>>('register.json', req);
    },
    verifyEmail: (token: string): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('verify_email/by_token.json', {}, {
            noAuth: true,
            ignoreError: true,
            headers: {
                Authorization: `Bearer ${token}`
            }
        } as ApiRequestConfig);
    },
    resendVerifyEmailByUnloginUser: (req: UserResendVerifyEmailRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('verify_email/resend.json', req);
    },
    requestResetPassword: (req: ForgetPasswordRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('forget_password/request.json', req);
    },
    resetPassword: ({ email, token, password }: { email: string, token: string, password: string }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('forget_password/reset/by_token.json', {
            email: email,
            password: password
        }, {
            noAuth: true,
            ignoreError: true,
            headers: {
                Authorization: `Bearer ${token}`
            }
        } as ApiRequestConfig);
    },
    logout: (): ApiResponsePromise<boolean> => {
        return axios.get<ApiResponse<boolean>>('logout.json');
    },
    refreshToken: (): ApiResponsePromise<TokenRefreshResponse> => {
        if (refreshingTokenPromise) {
            return refreshingTokenPromise;
        }

        let newToken: string | null;

        refreshingTokenPromise = new Promise((resolve, reject) => {
            axios.post<ApiResponse<TokenRefreshResponse>>('v1/tokens/refresh.json', {}, {
                ignoreBlocked: true
            } as ApiRequestConfig).then(response => {
                const data = response.data;

                if (data && data.success && data.result && data.result.newToken) {
                    newToken = data.result.newToken;
                } else {
                    newToken = getCurrentToken();
                }

                resolve(response);
            }).catch(error => {
                return reject(error);
            }).finally(() => {
                refreshingTokenPromise = null;

                const requests = blockedRequests.splice(0);
                requests.forEach(func => func(newToken));
            });
        });

        return refreshingTokenPromise;
    },
    getExternalAuths: (): ApiResponsePromise<UserExternalAuthInfoResponse[]> => {
        return axios.get<ApiResponse<UserExternalAuthInfoResponse[]>>('v1/users/external_auth/list.json');
    },
    unlinkExternalAuth: (req: UserExternalAuthUnlinkRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/users/external_auth/unlink.json', req);
    },
    linkExternalOAuth2: (req: OAuth2LinkRequest): ApiResponsePromise<string> => {
        return axios.post<ApiResponse<string>>('v1/users/external_auth/oauth2/link.json', req);
    },
    getTokens: (): ApiResponsePromise<TokenInfoResponse[]> => {
        return axios.get<ApiResponse<TokenInfoResponse[]>>('v1/tokens/list.json');
    },
    generateAPIToken: (req: TokenGenerateAPIRequest): ApiResponsePromise<TokenGenerateAPIResponse> => {
        return axios.post<ApiResponse<TokenGenerateAPIResponse>>('v1/tokens/generate/api.json', req);
    },
    generateMCPToken: (req: TokenGenerateMCPRequest): ApiResponsePromise<TokenGenerateMCPResponse> => {
        return axios.post<ApiResponse<TokenGenerateMCPResponse>>('v1/tokens/generate/mcp.json', req);
    },
    revokeToken: ({ tokenId, ignoreError }: { tokenId: string, ignoreError?: boolean }): ApiResponsePromise<boolean> => {
        const req: TokenRevokeRequest = {
            tokenId: tokenId
        };

        return axios.post<ApiResponse<boolean>>('v1/tokens/revoke.json', req, {
            ignoreError: !!ignoreError
        } as ApiRequestConfig);
    },
    revokeAllTokens: (): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/tokens/revoke_all.json');
    },
    getProfile: (): ApiResponsePromise<UserProfileResponse> => {
        return axios.get<ApiResponse<UserProfileResponse>>('v1/users/profile/get.json');
    },
    updateProfile: (req: UserProfileUpdateRequest): ApiResponsePromise<UserProfileUpdateResponse> => {
        return axios.post<ApiResponse<UserProfileUpdateResponse>>('v1/users/profile/update.json', req);
    },
    updateAvatar: ({ avatarFile }: { avatarFile: File }): ApiResponsePromise<UserProfileResponse> => {
        return axios.postForm<ApiResponse<UserProfileResponse>>('v1/users/avatar/update.json', {
            avatar: avatarFile
        }, {
            timeout: DEFAULT_UPLOAD_API_TIMEOUT
        });
    },
    removeAvatar: (): ApiResponsePromise<UserProfileResponse> => {
        return axios.post<ApiResponse<UserProfileResponse>>('v1/users/avatar/remove.json');
    },
    resendVerifyEmailByLoginedUser: (): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/users/verify_email/resend.json');
    },
    getUserApplicationCloudSettings: (): ApiResponsePromise<ApplicationCloudSetting[] | false> => {
        return axios.get<ApiResponse<ApplicationCloudSetting[] | false>>('v1/users/settings/cloud/get.json');
    },
    updateUserApplicationCloudSettings: (req: UserApplicationCloudSettingsUpdateRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/users/settings/cloud/update.json', req);
    },
    disableUserApplicationCloudSettings: (): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/users/settings/cloud/disable.json');
    },
    get2FAStatus: (): ApiResponsePromise<TwoFactorStatusResponse> => {
        return axios.get<ApiResponse<TwoFactorStatusResponse>>('v1/users/2fa/status.json');
    },
    enable2FA: (): ApiResponsePromise<TwoFactorEnableResponse> => {
        return axios.post<ApiResponse<TwoFactorEnableResponse>>('v1/users/2fa/enable/request.json');
    },
    confirmEnable2FA: (req: TwoFactorEnableConfirmRequest): ApiResponsePromise<TwoFactorEnableConfirmResponse> => {
        return axios.post<ApiResponse<TwoFactorEnableConfirmResponse>>('v1/users/2fa/enable/confirm.json', req);
    },
    disable2FA: (req: TwoFactorDisableRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/users/2fa/disable.json', req);
    },
    regenerate2FARecoveryCode: (req: TwoFactorRegenerateRecoveryCodeRequest): ApiResponsePromise<TwoFactorEnableConfirmResponse> => {
        return axios.post<ApiResponse<TwoFactorEnableConfirmResponse>>('v1/users/2fa/recovery/regenerate.json', req);
    },
    getUserDataStatistics: (): ApiResponsePromise<DataStatisticsResponse> => {
        return axios.get<ApiResponse<DataStatisticsResponse>>('v1/data/statistics.json');
    },
    getExportedUserData: (fileType: string, req?: ExportTransactionDataRequest): Promise<AxiosResponse<BlobPart>> => {
        let params = '';

        if (req) {
            const tagFilter = encodeURIComponent(req.tagFilter);
            const amountFilter = encodeURIComponent(req.amountFilter);
            const keyword = encodeURIComponent(req.keyword);
            params = `max_time=${req.maxTime}&min_time=${req.minTime}&type=${req.type}&category_ids=${req.categoryIds}&account_ids=${req.accountIds}&tag_filter=${tagFilter}&amount_filter=${amountFilter}&keyword=${keyword}&match_mode=${req.matchMode}`;
        } else {
            params = 'max_time=0&min_time=0&type=0&category_ids=&account_ids=&tag_filter=&amount_filter=&keyword=&match_mode=0';
        }

        if (fileType === 'csv') {
            return axios.get<BlobPart>('v1/data/export.csv?' + params, {
                timeout: DEFAULT_EXPORT_API_TIMEOUT
            } as ApiRequestConfig);
        } else if (fileType === 'tsv') {
            return axios.get<BlobPart>('v1/data/export.tsv?' + params, {
                timeout: DEFAULT_EXPORT_API_TIMEOUT
            } as ApiRequestConfig);
        } else {
            return Promise.reject('Parameter Invalid');
        }
    },
    clearAllData: (req: ClearDataRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/data/clear/all.json', req, {
            timeout: DEFAULT_CLEAR_ALL_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    clearAllTransactions: (req: ClearDataRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/data/clear/transactions.json', req, {
            timeout: DEFAULT_CLEAR_ALL_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    clearAllTransactionsOfAccount: (req: ClearAccountTransactionsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/data/clear/transactions/by_account.json', req, {
            timeout: DEFAULT_CLEAR_ALL_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    getAllAccounts: ({ visibleOnly }: { visibleOnly: boolean }): ApiResponsePromise<AccountInfoResponse[]> => {
        return axios.get<ApiResponse<AccountInfoResponse[]>>('v1/accounts/list.json?visible_only=' + visibleOnly);
    },
    getAccount: ({ id }: { id: string }): ApiResponsePromise<AccountInfoResponse> => {
        return axios.get<ApiResponse<AccountInfoResponse>>('v1/accounts/get.json?id=' + id);
    },
    addAccount: (req: AccountCreateRequest): ApiResponsePromise<AccountInfoResponse> => {
        return axios.post<ApiResponse<AccountInfoResponse>>('v1/accounts/add.json', req);
    },
    modifyAccount: (req: AccountModifyRequest): ApiResponsePromise<AccountInfoResponse> => {
        return axios.post<ApiResponse<AccountInfoResponse>>('v1/accounts/modify.json', req);
    },
    updateAccountLastReconciledTime: (req: AccountUpdateLastReconciledTimeRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/accounts/update/last_reconciled_time.json', req);
    },
    hideAccount: (req: AccountHideRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/accounts/hide.json', req);
    },
    moveAccount: (req: AccountMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/accounts/move.json', req);
    },
    deleteAccount: (req: AccountDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/accounts/delete.json', req);
    },
    deleteSubAccount: (req: AccountDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/accounts/sub_account/delete.json', req);
    },
    getTransactions: (req: TransactionListByMaxTimeRequest): ApiResponsePromise<TransactionInfoPageWrapperResponse> => {
        const tagFilter = encodeURIComponent(req.tagFilter);
        const amountFilter = encodeURIComponent(req.amountFilter);
        const keyword = encodeURIComponent(req.keyword);
        return axios.get<ApiResponse<TransactionInfoPageWrapperResponse>>(`v1/transactions/list.json?max_time=${req.maxTime}&min_time=${req.minTime}&type=${req.type}&category_ids=${req.categoryIds}&account_ids=${req.accountIds}&tag_filter=${tagFilter}&amount_filter=${amountFilter}&keyword=${keyword}&match_mode=${req.matchMode}&must_have_pictures=${!!req.mustHavePictures}&count=${req.count}&page=${req.page}&with_count=${req.withCount}&with_pictures=${!!req.withPictures}&trim_account=true&trim_category=true&trim_tag=true${req.excludeThirdParty ? '&exclude_third_party=true' : ''}`);
    },
    getAllTransactionsByMonth: (req: TransactionListInMonthByPageRequest): ApiResponsePromise<TransactionInfoPageWrapperResponse2> => {
        const tagFilter = encodeURIComponent(req.tagFilter);
        const amountFilter = encodeURIComponent(req.amountFilter);
        const keyword = encodeURIComponent(req.keyword);
        return axios.get<ApiResponse<TransactionInfoPageWrapperResponse2>>(`v1/transactions/list/by_month.json?year=${req.year}&month=${req.month}&type=${req.type}&category_ids=${req.categoryIds}&account_ids=${req.accountIds}&tag_filter=${tagFilter}&amount_filter=${amountFilter}&keyword=${keyword}&match_mode=${req.matchMode}&must_have_pictures=${!!req.mustHavePictures}&with_pictures=${!!req.withPictures}&trim_account=true&trim_category=true&trim_tag=true${req.excludeThirdParty ? '&exclude_third_party=true' : ''}`);
    },
    getAllTransactions: (req: TransactionAllListRequest): ApiResponsePromise<TransactionInfoResponse[]> => {
        return axios.get<ApiResponse<TransactionInfoResponse[]>>(`v1/transactions/list/all.json?trim_account=true&with_pictures=${!!req.withPictures}&trim_category=true&trim_tag=true&start_time=${req.startTime}&end_time=${req.endTime}`);
    },
    getReconciliationStatements: (req: TransactionReconciliationStatementRequest): ApiResponsePromise<TransactionReconciliationStatementResponse> => {
        return axios.get<ApiResponse<TransactionReconciliationStatementResponse>>(`v1/transactions/reconciliation_statements.json?account_id=${req.accountId}&start_time=${req.startTime}&end_time=${req.endTime}`);
    },
    getUnreconciledTransactionCounts: (req: TransactionUnreconciledCountRequest): ApiResponsePromise<TransactionUnreconciledCountResponse> => {
        return axios.get<ApiResponse<TransactionUnreconciledCountResponse>>(`v1/transactions/unreconciled_transaction_counts.json?account_ids=${req.accountIds.join(',')}`);
    },
    getTransactionStatistics: (req: TransactionStatisticRequest): ApiResponsePromise<TransactionStatisticResponse> => {
        const queryParams: string[] = [];

        if (req.startTime) {
            queryParams.push(`start_time=${req.startTime}`);
        }

        if (req.endTime) {
            queryParams.push(`end_time=${req.endTime}`);
        }

        if (req.tagFilter) {
            queryParams.push(`tag_filter=${encodeURIComponent(req.tagFilter)}`);
        }

        if (req.keyword) {
            queryParams.push(`keyword=${encodeURIComponent(req.keyword)}`);
        }

        if (req.matchMode) {
            queryParams.push(`match_mode=${req.matchMode}`);
        }

        if (req.excludeThirdParty) {
            queryParams.push('exclude_third_party=true');
        }

        return axios.get<ApiResponse<TransactionStatisticResponse>>(`v1/transactions/statistics.json?use_transaction_timezone=${req.useTransactionTimezone}` + (queryParams.length ? '&' + queryParams.join('&') : ''));
    },
    getTransactionStatisticsTrends: (req: TransactionStatisticTrendsRequest): ApiResponsePromise<TransactionStatisticTrendsResponseItem[]> => {
        const queryParams: string[] = [];

        if (req.startYearMonth) {
            queryParams.push(`start_year_month=${req.startYearMonth}`);
        }

        if (req.endYearMonth) {
            queryParams.push(`end_year_month=${req.endYearMonth}`);
        }

        if (req.tagFilter) {
            queryParams.push(`tag_filter=${encodeURIComponent(req.tagFilter)}`);
        }

        if (req.keyword) {
            queryParams.push(`keyword=${encodeURIComponent(req.keyword)}`);
        }

        if (req.matchMode) {
            queryParams.push(`match_mode=${req.matchMode}`);
        }

        return axios.get<ApiResponse<TransactionStatisticTrendsResponseItem[]>>(`v1/transactions/statistics/trends.json?use_transaction_timezone=${req.useTransactionTimezone}` + (queryParams.length ? '&' + queryParams.join('&') : ''));
    },
    getTransactionStatisticsAssetTrends: (req: TransactionStatisticAssetTrendsRequest): ApiResponsePromise<TransactionStatisticAssetTrendsResponseItem[]> => {
        const queryParams: string[] = [];

        if (req.startTime) {
            queryParams.push(`start_time=${req.startTime}`);
        }

        if (req.endTime) {
            queryParams.push(`end_time=${req.endTime}`);
        }

        return axios.get<ApiResponse<TransactionStatisticAssetTrendsResponseItem[]>>('v1/transactions/statistics/asset_trends.json' + (queryParams.length ? '?' + queryParams.join('&') : ''));
    },
    getTransactionAmounts: (params: TransactionAmountsRequestParams, excludeAccountIds: string[], excludeCategoryIds: string[], tagFilter: string, personalView?: boolean, excludeThirdParty?: boolean): ApiResponsePromise<TransactionAmountsResponse> => {
        const req = TransactionAmountsRequest.of(params);
        let queryParams = req.buildQuery();

        if (excludeAccountIds && excludeAccountIds.length) {
            queryParams = queryParams + `&exclude_account_ids=${excludeAccountIds.join(',')}`;
        }

        if (excludeCategoryIds && excludeCategoryIds.length) {
            queryParams = queryParams + `&exclude_category_ids=${excludeCategoryIds.join(',')}`;
        }

        if (tagFilter) {
            queryParams = queryParams + `&tag_filter=${encodeURIComponent(tagFilter)}`;
        }

        return axios.get<ApiResponse<TransactionAmountsResponse>>(`v1/transactions/amounts.json?${queryParams}${personalView ? '&personal_view=true' : ''}${excludeThirdParty ? '&exclude_third_party=true' : ''}`);
    },
    getTransactionDailyAmounts: (req: TransactionDailyAmountsRequest): ApiResponsePromise<TransactionDailyAmountsResponseItem[]> => {
        const queryParams: string[] = [
            `start_time=${req.startTime}`,
            `end_time=${req.endTime}`,
            `use_transaction_timezone=${req.useTransactionTimezone}`
        ];

        if (req.excludeAccountIds.length) {
            queryParams.push(`exclude_account_ids=${req.excludeAccountIds.join(',')}`);
        }

        if (req.excludeCategoryIds.length) {
            queryParams.push(`exclude_category_ids=${req.excludeCategoryIds.join(',')}`);
        }

        if (req.tagFilter) {
            queryParams.push(`tag_filter=${encodeURIComponent(req.tagFilter)}`);
        }

        return axios.get<ApiResponse<TransactionDailyAmountsResponseItem[]>>(`v1/transactions/amounts/daily.json?${queryParams.join('&')}${req.personalView ? '&personal_view=true' : ''}${req.excludeThirdParty ? '&exclude_third_party=true' : ''}`);
    },
    getTransaction: ({ id, withPictures }: { id: string, withPictures: boolean | undefined }): ApiResponsePromise<TransactionInfoResponse> => {
        if (!isDefined(withPictures)) {
            withPictures = true;
        }

        return axios.get<ApiResponse<TransactionInfoResponse>>(`v1/transactions/get.json?id=${id}&with_pictures=${withPictures}&trim_account=true&trim_category=true&trim_tag=true`);
    },
    addTransaction: (req: TransactionCreateRequest): ApiResponsePromise<TransactionInfoResponse> => {
        // financeapp: durable idempotency (issue #175); the server also falls back to clientSessionId
        return axios.post<ApiResponse<TransactionInfoResponse>>('v1/transactions/add.json', req, idempotencyHeaders(req.clientSessionId));
    },
    modifyTransaction: (req: TransactionModifyRequest): ApiResponsePromise<TransactionInfoResponse> => {
        return axios.post<ApiResponse<TransactionInfoResponse>>('v1/transactions/modify.json', req);
    },
    addTransactionBatch: (req: TransactionCreateBatchRequest): ApiResponsePromise<TransactionInfoResponse[]> => {
        return axios.post<ApiResponse<TransactionInfoResponse[]>>('v1/transactions/add_batch.json', req);
    },
    batchUpdateTransactionCategories: (req: TransactionBatchUpdateCategoryRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_update/category.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    batchUpdateTransactionAccounts: (req: TransactionBatchUpdateAccountRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_update/account.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    batchAddTagsToTransaction: (req: TransactionBatchAddTagsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_update/tag/add.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    batchRemoveTagsFromTransaction: (req: TransactionBatchRemoveTagsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_update/tag/remove.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    batchClearAllTagsFromTransaction: (req: TransactionBatchClearTagsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_update/tag/clear.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    moveAllTransactionsBetweenAccounts: (req: TransactionMoveBetweenAccountsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/move/all.json', req);
    },
    deleteTransaction: (req: TransactionDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/delete.json', req);
    },
    batchDeleteTransaction: (req: TransactionBatchDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transactions/batch_delete.json', req, {
            timeout: DEFAULT_BATCH_UPDATE_TRANSACTIONS_API_TIMEOUT
        } as ApiRequestConfig);
    },
    parseImportCustomFile: ({ fileType, fileEncoding, importFile }: { fileType: string, fileEncoding?: string, importFile: File }): ApiResponsePromise<string[][]> => {
        return axios.postForm<ApiResponse<string[][]>>('v1/transactions/parse_custom_file.json', {
            fileType: fileType,
            fileEncoding: fileEncoding,
            file: importFile
        }, {
            timeout: DEFAULT_UPLOAD_API_TIMEOUT
        } as ApiRequestConfig);
    },
    parseImportTransaction: ({ fileType, additionalOptions, aiAdditionalPrompt, fileEncoding, importFile, columnMapping, transactionTypeMapping, hasHeaderLine, timeFormat, timezoneFormat, amountDecimalSeparator, amountDigitGroupingSymbol, geoSeparator, geoOrder, tagSeparator, cancelableUuid }: { fileType: string, additionalOptions?: ImportFileTypeSupportedAdditionalOptions, aiAdditionalPrompt?: string, fileEncoding?: string, importFile: File, columnMapping?: Record<number, number>, transactionTypeMapping?: Record<string, TransactionType>, hasHeaderLine?: boolean, timeFormat?: string, timezoneFormat?: string, amountDecimalSeparator?: string, amountDigitGroupingSymbol?: string, geoSeparator?: string, geoOrder?: string, tagSeparator?: string, cancelableUuid?: string }): ApiResponsePromise<ImportTransactionResponsePageWrapper> => {
        let textualAdditionalOptions: string | undefined = undefined;
        let textualColumnMapping: string | undefined = undefined;
        let textualTransactionTypeMapping: string | undefined = undefined;
        let textualHasHeaderLine: string | undefined = undefined;

        if (additionalOptions) {
            textualAdditionalOptions = objectFieldWithValueToArrayItem(additionalOptions, true).join(',');
        }

        if (columnMapping) {
            textualColumnMapping = JSON.stringify(columnMapping);
        }

        if (transactionTypeMapping) {
            textualTransactionTypeMapping = JSON.stringify(transactionTypeMapping);
        }

        if (hasHeaderLine) {
            textualHasHeaderLine = 'true';
        }

        let timeout: number = DEFAULT_UPLOAD_API_TIMEOUT;

        if (fileType === 'ai_txt' || fileType === 'ai_image') {
            timeout = DEFAULT_LLM_API_TIMEOUT;
        }

        return axios.postForm<ApiResponse<ImportTransactionResponsePageWrapper>>('v1/transactions/parse_import.json', {
            fileType: fileType,
            options: textualAdditionalOptions,
            aiPrompt: aiAdditionalPrompt,
            fileEncoding: fileEncoding,
            file: importFile,
            columnMapping: textualColumnMapping,
            transactionTypeMapping: textualTransactionTypeMapping,
            hasHeaderLine: textualHasHeaderLine,
            timeFormat: timeFormat,
            timezoneFormat: timezoneFormat,
            amountDecimalSeparator: amountDecimalSeparator,
            amountDigitGroupingSymbol: amountDigitGroupingSymbol,
            geoSeparator: geoSeparator,
            geoOrder: geoOrder,
            tagSeparator: tagSeparator
        }, {
            timeout: timeout,
            cancelableUuid: cancelableUuid
        } as ApiRequestConfig);
    },
    importTransactions: (req: TransactionImportRequest): ApiResponsePromise<TransactionImportResponse> => {
        return axios.post<ApiResponse<TransactionImportResponse>>('v1/transactions/import.json', req, {
            timeout: DEFAULT_IMPORT_API_TIMEOUT
        } as ApiRequestConfig);
    },
    getImportTransactionsProcess: (clientSessionId: string): ApiResponsePromise<TransactionImportResponse | null> => {
        return axios.get<ApiResponse<TransactionImportResponse | null>>('v1/transactions/import/process.json?client_session_id=' + clientSessionId, {
            ignoreError: true
        } as ApiRequestConfig);
    },
    uploadTransactionPicture: ({ pictureFile, clientSessionId }: { pictureFile: File, clientSessionId?: string }): ApiResponsePromise<TransactionPictureInfoBasicResponse> => {
        return axios.postForm<ApiResponse<TransactionPictureInfoBasicResponse>>('v1/transaction/pictures/upload.json', {
            picture: pictureFile,
            clientSessionId: clientSessionId
        }, {
            timeout: DEFAULT_UPLOAD_API_TIMEOUT
        } as ApiRequestConfig);
    },
    removeUnusedTransactionPicture: (req: TransactionPictureUnusedDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/pictures/remove_unused.json', req);
    },
    getAllTransactionCategories: (): ApiResponsePromise<Record<number, TransactionCategoryInfoResponse[]>> => {
        return axios.get<ApiResponse<Record<number, TransactionCategoryInfoResponse[]>>>('v1/transaction/categories/list.json');
    },
    getTransactionCategory: ({ id }: { id: string }): ApiResponsePromise<TransactionCategoryInfoResponse> => {
        return axios.get<ApiResponse<TransactionCategoryInfoResponse>>('v1/transaction/categories/get.json?id=' + id);
    },
    addTransactionCategory: (req: TransactionCategoryCreateRequest): ApiResponsePromise<TransactionCategoryInfoResponse> => {
        return axios.post<ApiResponse<TransactionCategoryInfoResponse>>('v1/transaction/categories/add.json', req);
    },
    addTransactionCategoryBatch: (req: TransactionCategoryCreateBatchRequest): ApiResponsePromise<Record<number, TransactionCategoryInfoResponse[]>> => {
        return axios.post<ApiResponse<Record<number, TransactionCategoryInfoResponse[]>>>('v1/transaction/categories/add_batch.json', req);
    },
    modifyTransactionCategory: (req: TransactionCategoryModifyRequest): ApiResponsePromise<TransactionCategoryInfoResponse> => {
        return axios.post<ApiResponse<TransactionCategoryInfoResponse>>('v1/transaction/categories/modify.json', req);
    },
    hideTransactionCategory: (req: TransactionCategoryHideRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/categories/hide.json', req);
    },
    moveTransactionCategory: (req: TransactionCategoryMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/categories/move.json', req);
    },
    deleteTransactionCategory: (req: TransactionCategoryDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/categories/delete.json', req);
    },
    getAllTransactionTagGroups: (): ApiResponsePromise<TransactionTagGroupInfoResponse[]> => {
        return axios.get<ApiResponse<TransactionTagInfoResponse[]>>('v1/transaction/tags/groups/list.json');
    },
    getTransactionTagGroup: ({ id }: { id: string }): ApiResponsePromise<TransactionTagGroupInfoResponse> => {
        return axios.get<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/groups/get.json?id=' + id);
    },
    addTransactionTagGroup: (req: TransactionTagGroupCreateRequest): ApiResponsePromise<TransactionTagGroupInfoResponse> => {
        return axios.post<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/groups/add.json', req);
    },
    modifyTransactionTagGroup: (req: TransactionTagGroupModifyRequest): ApiResponsePromise<TransactionTagGroupInfoResponse> => {
        return axios.post<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/groups/modify.json', req);
    },
    moveTransactionTagGroup: (req: TransactionTagGroupMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/tags/groups/move.json', req);
    },
    deleteTransactionTagGroup: (req: TransactionTagGroupDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/tags/groups/delete.json', req);
    },
    getAllInstallmentPlans: (): ApiResponsePromise<InstallmentPlanResponse[]> => {
        return axios.get<ApiResponse<InstallmentPlanResponse[]>>('v1/finance/installments/list.json');
    },
    getInstallmentOutlook: (months: number = 12): ApiResponsePromise<InstallmentOutlookResponse> => {
        return axios.get<ApiResponse<InstallmentOutlookResponse>>(`v1/finance/installments/outlook.json?months=${months}`);
    },
    addInstallmentPlan: (req: InstallmentPlanCreateRequest, idempotencyKey?: string): ApiResponsePromise<InstallmentPlanResponse> => {
        return axios.post<ApiResponse<InstallmentPlanResponse>>('v1/finance/installments/add.json', req, idempotencyHeaders(idempotencyKey));
    },
    modifyInstallmentPlan: (req: InstallmentPlanCreateRequest & { readonly id: string }): ApiResponsePromise<InstallmentPlanResponse> => {
        return axios.post<ApiResponse<InstallmentPlanResponse>>('v1/finance/installments/modify.json', req);
    },
    deleteInstallmentPlan: (id: string): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/installments/delete.json', { id });
    },
    generateDueInstallments: (): ApiResponsePromise<InstallmentGenerateResponse> => {
        return axios.post<ApiResponse<InstallmentGenerateResponse>>('v1/finance/installments/generate.json', {});
    },
    getAllCategoryLimits: (): ApiResponsePromise<CategoryLimitResponse[]> => {
        return axios.get<ApiResponse<CategoryLimitResponse[]>>('v1/finance/limits/list.json');
    },
    getRecurringExpenses: (): ApiResponsePromise<RecurringExpensesResponse> => {
        return axios.get<ApiResponse<RecurringExpensesResponse>>('v1/finance/recurring/detect.json');
    },
    getProjection: (months: number): ApiResponsePromise<ProjectionResponse> => {
        return axios.get<ApiResponse<ProjectionResponse>>(`v1/finance/forecast/projection.json?months=${months}`);
    },
    getReserve: (): ApiResponsePromise<ReserveResponse> => {
        return axios.get<ApiResponse<ReserveResponse>>('v1/finance/reserve.json');
    },
    saveReserveSettings: (req: ReserveSettingsRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/reserve/settings.json', req);
    },
    getNetWorth: (months: number): ApiResponsePromise<NetWorthResponse> => {
        return axios.get<ApiResponse<NetWorthResponse>>(`v1/finance/networth/summary.json?months=${months}`);
    },
    getThirdPartyPending: (): ApiResponsePromise<ThirdPartyPendingResponse> => {
        return axios.get<ApiResponse<ThirdPartyPendingResponse>>('v1/finance/thirdparty/pending.json');
    },
    getLoanSummary: (): ApiResponsePromise<LoanSummaryResponse> => {
        return axios.get<ApiResponse<LoanSummaryResponse>>('v1/finance/loans/summary.json');
    },
    addLoan: (req: LoanAddRequest, idempotencyKey?: string): ApiResponsePromise<Loan> => {
        return axios.post<ApiResponse<Loan>>('v1/finance/loans/add.json', req, idempotencyHeaders(idempotencyKey));
    },
    modifyLoan: (req: LoanModifyRequest): ApiResponsePromise<Loan> => {
        return axios.post<ApiResponse<Loan>>('v1/finance/loans/modify.json', req);
    },
    deleteLoan: (id: string): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/loans/delete.json', { id });
    },
    addLoanPayment: (req: LoanPaymentRequest, idempotencyKey?: string): ApiResponsePromise<Loan> => {
        return axios.post<ApiResponse<Loan>>('v1/finance/loans/payments/add.json', req, idempotencyHeaders(idempotencyKey));
    },
    addLoanInterest: (req: { id: string, amount: number }, idempotencyKey?: string): ApiResponsePromise<Loan> => {
        return axios.post<ApiResponse<Loan>>('v1/finance/loans/interest/add.json', req, idempotencyHeaders(idempotencyKey));
    },
    writeOffLoan: (req: LoanWriteOffRequest, idempotencyKey?: string): ApiResponsePromise<Loan> => {
        return axios.post<ApiResponse<Loan>>('v1/finance/loans/write_off.json', req, idempotencyHeaders(idempotencyKey));
    },
    getCashBasis: (months: number): ApiResponsePromise<CashBasisResponse> => {
        return axios.get<ApiResponse<CashBasisResponse>>(`v1/finance/cashbasis/compare.json?months=${months}`);
    },
    getSafeToSpend: (): ApiResponsePromise<SafeToSpendResponse> => {
        return axios.get<ApiResponse<SafeToSpendResponse>>('v1/finance/forecast/safe-to-spend.json');
    },
    setSavingTarget: (req: { amount: number }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/forecast/saving-target.json', req);
    },
    getUpcomingPayments: (): ApiResponsePromise<UpcomingResponse> => {
        return axios.get<ApiResponse<UpcomingResponse>>('v1/finance/forecast/upcoming.json');
    },
    getDailyInsights: (): ApiResponsePromise<DailyInsightsResponse> => {
        return axios.get<ApiResponse<DailyInsightsResponse>>('v1/finance/insights/daily.json');
    },
    getTourStatus: (): ApiResponsePromise<{ seen: boolean, mode: string, pages: string[] }> => {
        return axios.get<ApiResponse<{ seen: boolean, mode: string, pages: string[] }>>('v1/finance/tour/get.json');
    },
    saveTourStatus: (req: { outcome: string, version: number, mode?: string }): ApiResponsePromise<{ seen: boolean }> => {
        return axios.post<ApiResponse<{ seen: boolean }>>('v1/finance/tour/save.json', req);
    },
    saveTourSeen: (req: { pages: string[] }): ApiResponsePromise<{ seen: boolean }> => {
        return axios.post<ApiResponse<{ seen: boolean }>>('v1/finance/tour/seen.json', req);
    },
    getCompanyAccounts: (): ApiResponsePromise<{ accountIds: string[] }> => {
        return axios.get<ApiResponse<{ accountIds: string[] }>>('v1/finance/company/accounts.json');
    },
    setCompanyAccount: (accountId: string, company: boolean): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/company/set.json', { accountId, company });
    },
    getTrips: (): ApiResponsePromise<TripSummaryResponse[]> => {
        return axios.get<ApiResponse<TripSummaryResponse[]>>('v1/finance/trips/list.json');
    },
    getTrip: (id: string): ApiResponsePromise<TripDetailResponse> => {
        return axios.get<ApiResponse<TripDetailResponse>>(`v1/finance/trips/get.json?id=${id}`);
    },
    saveTrip: (req: TripSaveRequest): ApiResponsePromise<TripResponse> => {
        return axios.post<ApiResponse<TripResponse>>(req.id ? 'v1/finance/trips/modify.json' : 'v1/finance/trips/add.json', req);
    },
    deleteTrip: (id: string): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/trips/delete.json', { id });
    },
    getCategoryLimitMonthStatus: ({ year, month }: { year: number, month: number }): ApiResponsePromise<CategoryLimitMonthStatusResponse> => {
        return axios.get<ApiResponse<CategoryLimitMonthStatusResponse>>(`v1/finance/limits/status.json?year=${year}&month=${month}`);
    },
    getFrequentEntries: (type: number): ApiResponsePromise<FrequentEntryResponse[]> => {
        return axios.get<ApiResponse<FrequentEntryResponse[]>>(`v1/finance/suggest/frequent.json?type=${type}`);
    },
    getSuggestedCategory: ({ comment, type }: { comment: string, type: number }): ApiResponsePromise<{ categoryId: string }> => {
        return axios.get<ApiResponse<{ categoryId: string }>>(`v1/finance/suggest/category.json?type=${type}&comment=${encodeURIComponent(comment)}`);
    },
    getCategoryLimitAverage: ({ categoryId, year, month }: { categoryId: string, year: number, month: number }): ApiResponsePromise<CategoryLimitAverageResponse> => {
        return axios.get<ApiResponse<CategoryLimitAverageResponse>>(`v1/finance/limits/average.json?categoryId=${categoryId}&year=${year}&month=${month}`);
    },
    saveCategoryLimit: (req: CategoryLimitSaveRequest): ApiResponsePromise<CategoryLimitResponse> => {
        return axios.post<ApiResponse<CategoryLimitResponse>>('v1/finance/limits/add.json', req);
    },
    modifyCategoryLimit: (req: CategoryLimitModifyRequest): ApiResponsePromise<CategoryLimitResponse> => {
        return axios.post<ApiResponse<CategoryLimitResponse>>('v1/finance/limits/modify.json', req);
    },
    deleteCategoryLimit: (req: CategoryLimitDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/limits/delete.json', req);
    },
    getFinanceCards: (req: YearMonthRequest): ApiResponsePromise<CardResponse[]> => {
        return axios.get<ApiResponse<CardResponse[]>>(`v1/finance/cards/list.json?year=${req.year}&month=${req.month}`);
    },
    getFinanceCardStatements: (req: CardStatementsRequest): ApiResponsePromise<CardStatementListItemResponse[]> => {
        return axios.get<ApiResponse<CardStatementListItemResponse[]>>(`v1/finance/cards/statements.json?accountId=${req.accountId || '0'}&fromYear=${req.fromYear}&fromMonth=${req.fromMonth}&toYear=${req.toYear}&toMonth=${req.toMonth}`);
    },
    saveFinanceCardSettings: (req: CardSettingsSaveRequest): ApiResponsePromise<CardSettingsResponse> => {
        return axios.post<ApiResponse<CardSettingsResponse>>('v1/finance/cards/settings/save.json', req);
    },
    deleteFinanceCardSettings: (req: CardSettingsDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/cards/settings/delete.json', req);
    },
    markFinanceCardStatementPaid: (req: CardStatementMarkPaidRequest): ApiResponsePromise<CardStatementResponse> => {
        return axios.post<ApiResponse<CardStatementResponse>>('v1/finance/cards/statement/mark_paid.json', req);
    },
    unmarkFinanceCardStatementPaid: (req: CardStatementUnmarkPaidRequest): ApiResponsePromise<CardStatementResponse> => {
        return axios.post<ApiResponse<CardStatementResponse>>('v1/finance/cards/statement/unmark_paid.json', req);
    },
    getCurrentBalances: (): ApiResponsePromise<CurrentBalanceResponse[]> => {
        return axios.get<ApiResponse<CurrentBalanceResponse[]>>('v1/finance/current-balance/list.json');
    },
    setCurrentBalance: (req: CurrentBalanceSetRequest): ApiResponsePromise<CurrentBalanceResponse> => {
        return axios.post<ApiResponse<CurrentBalanceResponse>>('v1/finance/current-balance/set.json', req);
    },
    setFinanceCardStatementTotal: (req: CardStatementSetTotalRequest): ApiResponsePromise<CardStatementResponse> => {
        return axios.post<ApiResponse<CardStatementResponse>>('v1/finance/cards/statement/set_total.json', req);
    },
    checkFinanceCardStatementPdf: (req: StatementCheckRequest): ApiResponsePromise<StatementCheckResponse> => {
        return axios.postForm<ApiResponse<StatementCheckResponse>>('v1/finance/cards/statement-check.json', {
            accountId: req.accountId,
            year: req.year,
            month: req.month,
            statement: req.file
        }, {
            timeout: DEFAULT_UPLOAD_API_TIMEOUT
        } as ApiRequestConfig);
    },
    getAllRecurringBills: (): ApiResponsePromise<RecurringBillResponse[]> => {
        return axios.get<ApiResponse<RecurringBillResponse[]>>('v1/finance/bills/list.json');
    },
    addRecurringBill: (req: RecurringBillSaveRequest): ApiResponsePromise<RecurringBillResponse> => {
        return axios.post<ApiResponse<RecurringBillResponse>>('v1/finance/bills/add.json', req);
    },
    modifyRecurringBill: (req: RecurringBillSaveRequest): ApiResponsePromise<RecurringBillResponse> => {
        return axios.post<ApiResponse<RecurringBillResponse>>('v1/finance/bills/modify.json', req);
    },
    deleteRecurringBill: (req: RecurringBillDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/bills/delete.json', req);
    },
    getRecurringBillOccurrences: (req: YearMonthRequest): ApiResponsePromise<RecurringBillOccurrenceResponse[]> => {
        return axios.get<ApiResponse<RecurringBillOccurrenceResponse[]>>(`v1/finance/bills/occurrences.json?year=${req.year}&month=${req.month}`);
    },
    markRecurringBillPaid: (req: RecurringBillMarkPaidRequest): ApiResponsePromise<RecurringBillOccurrenceResponse> => {
        return axios.post<ApiResponse<RecurringBillOccurrenceResponse>>('v1/finance/bills/occurrences/mark_paid.json', req);
    },
    unmarkRecurringBillPaid: (req: RecurringBillUnmarkPaidRequest): ApiResponsePromise<RecurringBillOccurrenceResponse> => {
        return axios.post<ApiResponse<RecurringBillOccurrenceResponse>>('v1/finance/bills/occurrences/unmark_paid.json', req);
    },
    getAchievements: (): ApiResponsePromise<AchievementsResponse> => {
        return axios.get<ApiResponse<AchievementsResponse>>('v1/finance/achievements/list.json');
    },
    markAchievementsSeen: (keys: string[]): ApiResponsePromise<AchievementsSeenResponse> => {
        return axios.post<ApiResponse<AchievementsSeenResponse>>('v1/finance/achievements/mark_seen.json', { keys });
    },
    getAllGoals: (): ApiResponsePromise<GoalResponse[]> => {
        return axios.get<ApiResponse<GoalResponse[]>>('v1/finance/goals/list.json');
    },
    addGoal: (req: GoalSaveRequest): ApiResponsePromise<GoalResponse> => {
        return axios.post<ApiResponse<GoalResponse>>('v1/finance/goals/add.json', req);
    },
    addGoalWithJar: (req: GoalWithJarCreateRequest, idempotencyKey?: string): ApiResponsePromise<GoalResponse> => {
        return axios.post<ApiResponse<GoalResponse>>('v1/finance/goals/add_with_jar.json', req, idempotencyHeaders(idempotencyKey));
    },
    modifyGoal: (req: GoalSaveRequest): ApiResponsePromise<GoalResponse> => {
        return axios.post<ApiResponse<GoalResponse>>('v1/finance/goals/modify.json', req);
    },
    deleteGoal: ({ id }: { id: string }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/goals/delete.json', { id });
    },
    getGoalContributions: ({ goalId }: { goalId: string }): ApiResponsePromise<GoalContributionResponse[]> => {
        return axios.get<ApiResponse<GoalContributionResponse[]>>(`v1/finance/goals/contributions/list.json?id=${encodeURIComponent(goalId)}`);
    },
    addGoalContribution: (req: GoalContributionCreateRequest, idempotencyKey?: string): ApiResponsePromise<GoalContributionResponse> => {
        return axios.post<ApiResponse<GoalContributionResponse>>('v1/finance/goals/contributions/add.json', req, idempotencyHeaders(idempotencyKey));
    },
    deleteGoalContribution: ({ id }: { id: string }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/goals/contributions/delete.json', { id });
    },
    getLoginEvents: (): ApiResponsePromise<LoginEventResponse[]> => {
        return axios.get<ApiResponse<LoginEventResponse[]>>('v1/finance/security/login_events.json');
    },
    acknowledgeLoginEvents: (id?: string): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/security/login_events/acknowledge.json', { id: id ?? '' });
    },
    getAllSavingsBoxes: (): ApiResponsePromise<SavingsBoxResponse[]> => {
        return axios.get<ApiResponse<SavingsBoxResponse[]>>('v1/finance/savings/list.json');
    },
    getSavingsMonths: (): ApiResponsePromise<SavingsMonthResponse[]> => {
        return axios.get<ApiResponse<SavingsMonthResponse[]>>('v1/finance/savings/months.json');
    },
    getSavingsBox: ({ accountId }: { accountId: string }): ApiResponsePromise<SavingsBoxDetailResponse> => {
        return axios.get<ApiResponse<SavingsBoxDetailResponse>>(`v1/finance/savings/get.json?accountId=${encodeURIComponent(accountId)}`);
    },
    saveSavingsBox: (req: SavingsBoxSaveRequest, idempotencyKey?: string): ApiResponsePromise<SavingsBoxResponse> => {
        return axios.post<ApiResponse<SavingsBoxResponse>>('v1/finance/savings/save.json', req, idempotencyHeaders(idempotencyKey));
    },
    deleteSavingsBox: (req: { accountId: string, toAccountId?: string, balance?: number }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/savings/delete.json', req);
    },
    checkSavingsBox: (req: SavingsCheckRequest): ApiResponsePromise<SavingsSuggestionResponse> => {
        return axios.post<ApiResponse<SavingsSuggestionResponse>>('v1/finance/savings/check.json', req);
    },
    confirmSavingsBoxCheck: (req: SavingsConfirmRequest): ApiResponsePromise<SavingsCheckResponse> => {
        return axios.post<ApiResponse<SavingsCheckResponse>>('v1/finance/savings/confirm.json', req);
    },
    getInvestmentMarket: (): ApiResponsePromise<MarketResponse> => {
        return axios.get<ApiResponse<MarketResponse>>('v1/finance/investments/market.json');
    },
    compareInvestments: ({ amount, days, cdbBp, lciBp }: CompareRequest): ApiResponsePromise<ComparisonResponse> => {
        return axios.get<ApiResponse<ComparisonResponse>>(`v1/finance/investments/compare.json?amount=${amount}&days=${days}&cdbBp=${cdbBp}&lciBp=${lciBp}`);
    },
    getAllInvestments: (): ApiResponsePromise<InvestmentResponse[]> => {
        return axios.get<ApiResponse<InvestmentResponse[]>>('v1/finance/investments/list.json');
    },
    getInvestmentDividends: (): ApiResponsePromise<InvestmentDividendsResponse> => {
        return axios.get<ApiResponse<InvestmentDividendsResponse>>('v1/finance/investments/dividends/list.json');
    },
    createInvestmentDividend: (req: InvestmentDividendCreateRequest, idempotencyKey?: string): ApiResponsePromise<unknown> => {
        return axios.post<ApiResponse<unknown>>('v1/finance/investments/dividends/create.json', req, idempotencyHeaders(idempotencyKey));
    },
    modifyInvestmentDividend: (req: InvestmentDividendModifyRequest): ApiResponsePromise<unknown> => {
        return axios.post<ApiResponse<unknown>>('v1/finance/investments/dividends/modify.json', req);
    },
    receiveInvestmentDividend: (req: InvestmentDividendModifyRequest, idempotencyKey?: string): ApiResponsePromise<unknown> => {
        return axios.post<ApiResponse<unknown>>('v1/finance/investments/dividends/receive.json', req, idempotencyHeaders(idempotencyKey));
    },
    deleteInvestmentDividend: (req: { id: string }): ApiResponsePromise<unknown> => {
        return axios.post<ApiResponse<unknown>>('v1/finance/investments/dividends/delete.json', req);
    },
    getInvestmentEvolution: (): ApiResponsePromise<EvolutionResponse> => {
        return axios.get<ApiResponse<EvolutionResponse>>('v1/finance/investments/evolution.json');
    },
    getInvestmentNotices: (): ApiResponsePromise<InvestmentNotice[]> => {
        return axios.get<ApiResponse<InvestmentNotice[]>>('v1/finance/investments/notices.json');
    },
    dismissInvestmentNotice: (req: InvestmentDismissNoticeRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/investments/dismiss_notice.json', req);
    },
    createInvestment: (req: InvestmentCreateRequest, idempotencyKey?: string): ApiResponsePromise<InvestmentResponse> => {
        return axios.post<ApiResponse<InvestmentResponse>>('v1/finance/investments/create.json', req, idempotencyHeaders(idempotencyKey));
    },
    modifyInvestment: (req: InvestmentModifyRequest): ApiResponsePromise<InvestmentResponse> => {
        return axios.post<ApiResponse<InvestmentResponse>>('v1/finance/investments/modify.json', req);
    },
    deleteInvestment: (req: InvestmentDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/investments/delete.json', req);
    },
    depositInvestment: (req: InvestmentDepositRequest, idempotencyKey?: string): ApiResponsePromise<InvestmentResponse> => {
        return axios.post<ApiResponse<InvestmentResponse>>('v1/finance/investments/deposit.json', req, idempotencyHeaders(idempotencyKey));
    },
    redeemInvestment: (req: InvestmentRedeemRequest, idempotencyKey?: string): ApiResponsePromise<InvestmentResponse> => {
        return axios.post<ApiResponse<InvestmentResponse>>('v1/finance/investments/redeem.json', req, idempotencyHeaders(idempotencyKey));
    },
    confirmInvestmentValue: (req: InvestmentValueRequest): ApiResponsePromise<InvestmentValueResponse> => {
        return axios.post<ApiResponse<InvestmentValueResponse>>('v1/finance/investments/confirm_value.json', req);
    },
    getScheduleOverrides: ({ fromYear, fromMonth }: { fromYear: number, fromMonth: number }): ApiResponsePromise<ScheduleOverrideResponse[]> => {
        return axios.get<ApiResponse<ScheduleOverrideResponse[]>>(`v1/finance/schedules/overrides/list.json?from_year=${fromYear}&from_month=${fromMonth}`);
    },
    addScheduleOverride: (req: ScheduleOverrideCreateRequest): ApiResponsePromise<ScheduleOverrideResponse> => {
        return axios.post<ApiResponse<ScheduleOverrideResponse>>('v1/finance/schedules/overrides/add.json', req);
    },
    deleteScheduleOverride: ({ id }: { id: string }): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/finance/schedules/overrides/delete.json', { id });
    },
    getAllTransactionTags: (): ApiResponsePromise<TransactionTagInfoResponse[]> => {
        return axios.get<ApiResponse<TransactionTagInfoResponse[]>>('v1/transaction/tags/list.json');
    },
    getTransactionTag: ({ id }: { id: string }): ApiResponsePromise<TransactionTagInfoResponse> => {
        return axios.get<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/get.json?id=' + id);
    },
    addTransactionTag: (req: TransactionTagCreateRequest): ApiResponsePromise<TransactionTagInfoResponse> => {
        return axios.post<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/add.json', req);
    },
    addTransactionTagBatch: (req: TransactionTagCreateBatchRequest): ApiResponsePromise<TransactionTagInfoResponse[]> => {
        return axios.post<ApiResponse<TransactionTagInfoResponse[]>>('v1/transaction/tags/add_batch.json', req);
    },
    modifyTransactionTag: (req: TransactionTagModifyRequest): ApiResponsePromise<TransactionTagInfoResponse> => {
        return axios.post<ApiResponse<TransactionTagInfoResponse>>('v1/transaction/tags/modify.json', req);
    },
    hideTransactionTag: (req: TransactionTagHideRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/tags/hide.json', req);
    },
    moveTransactionTag: (req: TransactionTagMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/tags/move.json', req);
    },
    deleteTransactionTag: (req: TransactionTagDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/tags/delete.json', req);
    },
    getAllTransactionTemplates: ({ templateType, scheduledStatus }: { templateType: number, scheduledStatus?: ScheduledTransactionStatus }): ApiResponsePromise<TransactionTemplateInfoResponse[]> => {
        return axios.get<ApiResponse<TransactionTemplateInfoResponse[]>>('v1/transaction/templates/list.json?template_type=' + templateType + (scheduledStatus ? '&scheduled_status=' + scheduledStatus : ''));
    },
    getScheduledTransactionsInMonth: ({ year, month }: { year: number, month: number }): ApiResponsePromise<ScheduledTransactionOccurrenceResponse[]> => {
        return axios.get<ApiResponse<ScheduledTransactionOccurrenceResponse[]>>(`v1/transaction/templates/schedules/by_month.json?year=${year}&month=${month}`);
    },
    getTransactionTemplate: ({ id }: { id: string }): ApiResponsePromise<TransactionTemplateInfoResponse> => {
        return axios.get<ApiResponse<TransactionTemplateInfoResponse>>('v1/transaction/templates/get.json?id=' + id);
    },
    addTransactionTemplate: (req: TransactionTemplateCreateRequest): ApiResponsePromise<TransactionTemplateInfoResponse> => {
        return axios.post<ApiResponse<TransactionTemplateInfoResponse>>('v1/transaction/templates/add.json', req);
    },
    modifyTransactionTemplate: (req: TransactionTemplateModifyRequest): ApiResponsePromise<TransactionTemplateInfoResponse> => {
        return axios.post<ApiResponse<TransactionTemplateInfoResponse>>('v1/transaction/templates/modify.json', req);
    },
    hideTransactionTemplate: (req: TransactionTemplateHideRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/templates/hide.json', req);
    },
    moveTransactionTemplate: (req: TransactionTemplateMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/templates/move.json', req);
    },
    deleteTransactionTemplate: (req: TransactionTemplateDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/transaction/templates/delete.json', req);
    },
    getAllExplorations: (): ApiResponsePromise<InsightsExplorerInfoResponse[]> => {
        return axios.get<ApiResponse<InsightsExplorerInfoResponse[]>>('v1/insights/explorers/list.json');
    },
    getExploration: ({ id }: { id: string }): ApiResponsePromise<InsightsExplorerInfoResponse> => {
        return axios.get<ApiResponse<InsightsExplorerInfoResponse>>('v1/insights/explorers/get.json?id=' + id);
    },
    addExploration: (req: InsightsExplorerCreateRequest): ApiResponsePromise<InsightsExplorerInfoResponse> => {
        return axios.post<ApiResponse<InsightsExplorerInfoResponse>>('v1/insights/explorers/add.json', req);
    },
    modifyExploration: (req: InsightsExplorerModifyRequest): ApiResponsePromise<InsightsExplorerInfoResponse> => {
        return axios.post<ApiResponse<InsightsExplorerInfoResponse>>('v1/insights/explorers/modify.json', req);
    },
    hideExploration: (req: InsightsExplorerHideRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/insights/explorers/hide.json', req);
    },
    moveExploration: (req: InsightsExplorerMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/insights/explorers/move.json', req);
    },
    deleteExploration: (req: InsightsExplorerDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/insights/explorers/delete.json', req);
    },
    recognizeTransactionText: ({ text }: { text: string }): ApiResponsePromise<RecognizedTransactionResponse> => {
        return axios.post<ApiResponse<RecognizedTransactionResponse>>('v1/llm/transactions/recognize_text.json', {
            text: text
        }, {
            timeout: DEFAULT_LLM_API_TIMEOUT
        } as ApiRequestConfig);
    },
    recognizeReceiptImage: ({ imageFile, cancelableUuid }: { imageFile: File, cancelableUuid?: string }): ApiResponsePromise<RecognizedTransactionResponse> => {
        return axios.postForm<ApiResponse<RecognizedTransactionResponse>>('v1/llm/transactions/recognize_receipt_image.json', {
            image: imageFile
        }, {
            timeout: DEFAULT_LLM_API_TIMEOUT,
            cancelableUuid: cancelableUuid
        } as ApiRequestConfig);
    },
    generateCode: (req: CodingAssistantRequest, cancelableUuid?: string): ApiResponsePromise<CodingAssistantResponse> => {
        return axios.post<ApiResponse<CodingAssistantResponse>>('v1/llm/code/generate.json', req, {
            timeout: DEFAULT_LLM_API_TIMEOUT,
            cancelableUuid: cancelableUuid
        } as ApiRequestConfig);
    },
    getAllUserCustomIcons: (): ApiResponsePromise<UserCustomIconListResponse> => {
        return axios.get<ApiResponse<UserCustomIconListResponse>>('v1/custom_icons/list.json');
    },
    uploadUserCustomIcon: ({ iconFile, clientSessionId }: { iconFile: File, clientSessionId?: string }): ApiResponsePromise<UserCustomIconInfoResponse> => {
        return axios.postForm<ApiResponse<UserCustomIconInfoResponse>>('v1/custom_icons/upload.json', {
            icon: iconFile,
            clientSessionId: clientSessionId
        }, {
            timeout: DEFAULT_UPLOAD_API_TIMEOUT
        } as ApiRequestConfig);
    },
    moveUserCustomIcons: (req: UserCustomIconMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/custom_icons/move.json', req);
    },
    deleteUserCustomIcon: (req: UserCustomIconDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/custom_icons/delete.json', req);
    },
    getImportPresets: (): ApiResponsePromise<ImportPresetInfoResponse[]> => {
        return axios.get<ApiResponse<ImportPresetInfoResponse[]>>('v1/import_presets/list.json');
    },
    getImportPreset: ({ id }: { id: string }): ApiResponsePromise<ImportPresetInfoResponse> => {
        return axios.get<ApiResponse<ImportPresetInfoResponse>>('v1/import_presets/get.json?id=' + id);
    },
    addImportPreset: (req: ImportPresetCreateRequest): ApiResponsePromise<ImportPresetInfoResponse> => {
        return axios.post<ApiResponse<ImportPresetInfoResponse>>('v1/import_presets/add.json', req);
    },
    modifyImportPreset: (req: ImportPresetModifyRequest): ApiResponsePromise<ImportPresetInfoResponse> => {
        return axios.post<ApiResponse<ImportPresetInfoResponse>>('v1/import_presets/modify.json', req);
    },
    moveImportPreset: (req: ImportPresetMoveRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/import_presets/move.json', req);
    },
    deleteImportPreset: (req: ImportPresetDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/import_presets/delete.json', req);
    },
    getLatestExchangeRates: (param: { ignoreError?: boolean }): ApiResponsePromise<LatestExchangeRateResponse> => {
        return axios.get<ApiResponse<LatestExchangeRateResponse>>('v1/exchange_rates/latest.json', {
            ignoreError: !!param.ignoreError,
            timeout: getExchangeRatesRequestTimeout() || DEFAULT_API_TIMEOUT
        } as ApiRequestConfig);
    },
    updateUserCustomExchangeRate: (req: UserCustomExchangeRateUpdateRequest): ApiResponsePromise<UserCustomExchangeRateUpdateResponse> => {
        return axios.post<ApiResponse<UserCustomExchangeRateUpdateResponse>>('v1/exchange_rates/user_custom/update.json', req);
    },
    deleteUserCustomExchangeRate: (req: UserCustomExchangeRateDeleteRequest): ApiResponsePromise<boolean> => {
        return axios.post<ApiResponse<boolean>>('v1/exchange_rates/user_custom/delete.json', req);
    },
    getServerVersion: (): ApiResponsePromise<VersionInfo> => {
        return axios.get<ApiResponse<VersionInfo>>('v1/systems/version.json');
    },
    cancelRequest: (cancelableUuid: string) => {
        cancelableRequests[cancelableUuid] = true;
    },
    generateOAuth2LoginUrl: (platform: 'mobile' | 'desktop', clientSessionId: string): string => {
        return `${getBasePath()}/oauth2/login?platform=${platform}&client_session_id=${clientSessionId}`;
    },
    generateQrCodeUrl: (qrCodeName: string): string => {
        return `${getBasePath()}${BASE_QRCODE_PATH}/${qrCodeName}.png`;
    },
    getMapProxyTileImageAndAnnotationImageUrlPatterns(): string[] {
        return [
            `.*${BASE_PROXY_URL_PATH}/map/tile/[^/]+/[^/]+/[^/]+\\.png\\?provider=[^&]+.*$`,
            `.*${BASE_PROXY_URL_PATH}/map/annotation/[^/]+/[^/]+/[^/]+\\.png\\?provider=[^&]+.*$`
        ];
    },
    generateMapProxyTileImageUrl: (mapProvider: string, language: string, token: string): string => {
        let url = `${getBasePath()}${BASE_PROXY_URL_PATH}/map/tile/{z}/{x}/{y}.png?provider=${mapProvider}&token=${token}`;

        if (language) {
            url = url + `&language=${language}`;
        }

        return url;
    },
    generateMapProxyAnnotationImageUrl: (mapProvider: string, language: string, token: string): string => {
        let url = `${getBasePath()}${BASE_PROXY_URL_PATH}/map/annotation/{z}/{x}/{y}.png?provider=${mapProvider}&token=${token}`;

        if (language) {
            url = url + `&language=${language}`;
        }

        return url;
    },
    generateGoogleMapJavascriptUrl: (language: string | undefined, callbackFnName: string): string => {
        let url = `${GOOGLE_MAP_JAVASCRIPT_URL}?key=${getGoogleMapAPIKey()}&libraries=core,marker&callback=${callbackFnName}`;

        if (language) {
            url = url + `&language=${language}`;
        }

        return url;
    },
    generateBaiduMapJavascriptUrl: (callbackFnName: string): string => {
        return `${BAIDU_MAP_JAVASCRIPT_URL}&ak=${getBaiduMapAK()}&callback=${callbackFnName}`;
    },
    generateAmapJavascriptUrl: (callbackFnName: string): string => {
        return `${AMAP_JAVASCRIPT_URL}&key=${getAmapApplicationKey()}&plugin=AMap.ToolBar&callback=${callbackFnName}`;
    },
    generateAmapApiInternalProxyUrl: (): string => {
        return `${window.location.origin}${getBasePath()}${BASE_AMAP_API_PROXY_URL_PATH}`;
    }
};
