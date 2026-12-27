// Colors of the dark theme, desktop and phone (docs/design/direcao-visual.md, section 0).
// This is the only place with their values: scripts read DARK_PALETTE, styles read the
// `--ebk-dark-*` variables published by applyDarkPaletteVariables(). The light theme is not here.
export const DARK_PALETTE = {
    background: '#0f141a',
    card: '#161c24',
    cardBorder: '#2a333f',
    // soft background: a card inside a card, selected items
    cardInner: '#212a35',
    selected: '#212a35',
    track: '#242d38',
    grid: '#2a333f',
    text: '#d3dae3',
    muted: '#8b96a5',
    // links and active items
    brand: '#7aa7d9',
    onBrand: '#0f141a',
    // progress bars and the single series of a chart
    bar: '#5f8cc0',
    barHighlight: '#c2dcf8',
    // accounts and transfers
    slate: '#2a333f',
    // the "safe to spend" card
    hero: '#1b2838',
    heroBorder: '#34486a',
    // main action
    action: '#3f6fa8',
    onAction: '#f0f4f8',
    // the amount that is left
    amount: '#e3e9f0',
    expense: '#e0847f',
    income: '#6dbb8d',
    amber: '#cf9f52',
    // money that went out, next to money that came in
    chartOut: '#44556d',
    chartShade: '#45678f',
    celebration: '#14263d',
    confettiBlue: '#5aa2f0',
    confettiWhite: '#f0f4f8',
    confettiPink: '#f48fb1',
    confettiYellow: '#f5c451'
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
