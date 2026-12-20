export const SW_SHARE_CACHE_NAME: string = 'ezbookkeeping-share-cache';

export const SW_MESSAGE_TYPE_UPDATE_MAP_CACHE_CONFIG: string = 'UPDATE_MAP_CACHE_CONFIG';
export const SW_MESSAGE_TYPE_UPDATE_MAP_CACHE_CONFIG_RESPONSE: string = 'UPDATE_MAP_CACHE_CONFIG_RESPONSE';

export const MAP_CACHE_MAX_ENTRIES: number = 1000;

export const SW_MESSAGE_TYPE_UPDATE_TRANSACTION_PICTURE_CACHE_CONFIG: string = 'UPDATE_TRANSACTION_PICTURE_CACHE_CONFIG';
export const SW_MESSAGE_TYPE_UPDATE_TRANSACTION_PICTURE_CACHE_CONFIG_RESPONSE: string = 'UPDATE_TRANSACTION_PICTURE_CACHE_CONFIG_RESPONSE';

export const TRANSACTION_PICTURE_CACHE_MAX_ENTRIES: number = 1000;

export const SW_API_CACHE_NAME: string = 'financeapp-api-v1';
export const SW_API_CACHE_MAX_ENTRIES: number = 200;
export const SW_API_CACHE_MAX_AGE_MILLISECONDS: number = 35 * 24 * 60 * 60 * 1000;
export const SW_MESSAGE_TYPE_CLEAR_API_CACHE: string = 'CLEAR_API_CACHE';
export const API_FROM_CACHE_HEADER: string = 'x-financeapp-from-cache';
export const API_CACHE_TIME_HEADER: string = 'x-financeapp-cache-time';
