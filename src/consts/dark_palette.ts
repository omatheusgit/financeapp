// Colors of the dark theme, desktop and phone (docs/design/direcao-visual.md, section 0).
// This is the only place with their values: scripts read DARK_PALETTE, styles read the
// `--ebk-dark-*` variables published by applyDarkPaletteVariables(). The light theme is not here.
export const DARK_PALETTE = {
    background: '#111111',
    card: '#1b1b1b',
    cardInner: '#242424',
    track: '#2c2e35',
    grid: '#2a2a2f',
    selected: '#262a36',
    text: '#f2f2f3',
    muted: '#a3adb3',
    // links, bars, active items and the single series of a chart
    brand: '#9db0ff',
    onBrand: '#101536',
    // accounts and transfers
    slate: '#414a8c',
    // the "safe to spend" card
    hero: '#2f4cc0',
    heroSoft: '#b9c6ff',
    // main action and the amount that is left
    highlight: '#d6f34c',
    onHighlight: '#1b1a2e',
    expense: '#ff6369',
    income: '#2fc18f',
    amber: '#f2b134',
    // money that went out, next to money that came in
    chartOut: '#6d77a8',
    chartLeftOver: '#c7d2ff',
    chartShade2: '#7f92e6',
    chartShade3: '#5c6fc0',
    chartShade4: '#434f8f'
} as const;

function toRgb(color: string): string {
    return [1, 3, 5].map(start => parseInt(color.substring(start, start + 2), 16)).join(', ');
}

// Publishes `--ebk-dark-<name>` and `--ebk-dark-<name>-rgb` on <html>. Call once at startup.
export function applyDarkPaletteVariables(): void {
    for (const [name, color] of Object.entries(DARK_PALETTE)) {
        const variable = `--ebk-dark-${name.replace(/[A-Z0-9]/g, letter => `-${letter.toLowerCase()}`)}`;
        document.documentElement.style.setProperty(variable, color);
        document.documentElement.style.setProperty(`${variable}-rgb`, toRgb(color));
    }
}
