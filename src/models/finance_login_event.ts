// Login events (pkg/finance/loginevents).

export interface LoginEventResponse {
    readonly id: string;
    readonly tokenId: string;
    readonly clientIp: string;
    readonly userAgent: string;
    readonly isNewDevice: boolean;
    readonly acknowledged: boolean;
    readonly createdUnixTime: number;
    readonly device: string;
}
