// The server builds picture addresses from "root_url". The page may be open at another address
// (Tailscale, an IP), where the content security policy blocks it, so load it from the page's own.
export function toAppPictureUrl(url: string): string {
    const match = /(?:^|\/)(pictures\/\d+\.\w+(?:\?.*)?)$/.exec(url);

    return match ? match[1] as string : url;
}
