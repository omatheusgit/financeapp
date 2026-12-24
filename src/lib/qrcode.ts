import services from './services.ts';
import { getConfiguredMobileUrl } from './server_settings.ts';
import { getBasePath } from './web.ts';

export function getMobileUrlQrCodePath(): string {
    const path = services.generateQrCodeUrl('mobile_url');
    return window.location.protocol === 'https:' ? `${path}?secure=1` : path;
}

function isLocalOnlyHost(host: string): boolean {
    return host === 'localhost' || host.endsWith('.localhost') || host.startsWith('127.') || host === '[::1]' || host === '0.0.0.0';
}

// the address a phone can open, or an empty string when the app is only known as "localhost"
export function getMobileAddress(): string {
    const configured = getConfiguredMobileUrl();

    if (configured) {
        return configured;
    }

    return isLocalOnlyHost(window.location.hostname) ? '' : `${window.location.origin}${getBasePath()}/mobile`;
}
