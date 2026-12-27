// Guards the visual decisions of the owner (docs/adr/0012 and 0013). A failure here means a decided
// color or font changed: that needs a new decision, not a new expected value.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { describe, expect, it } from 'vitest';

import { DARK_PALETTE } from '../dark_palette.ts';

function source(path: string): string {
    return readFileSync(fileURLToPath(new URL(`../../${path}`, import.meta.url)), 'utf8');
}

describe('decided dark theme (ADR-0013)', () => {
    it('keeps the neutral palette', () => {
        expect(DARK_PALETTE).toEqual({
            background: '#0f141a',
            card: '#161c24',
            cardBorder: '#2a333f',
            cardInner: '#212a35',
            selected: '#212a35',
            track: '#242d38',
            grid: '#2a333f',
            text: '#d3dae3',
            muted: '#8b96a5',
            brand: '#7aa7d9',
            onBrand: '#0f141a',
            bar: '#5f8cc0',
            barHighlight: '#c2dcf8',
            slate: '#2a333f',
            hero: '#1b2838',
            heroBorder: '#34486a',
            action: '#3f6fa8',
            onAction: '#f0f4f8',
            amount: '#e3e9f0',
            expense: '#e0847f',
            income: '#6dbb8d',
            amber: '#cf9f52',
            chartOut: '#44556d',
            chartShade: '#45678f',
            celebration: '#14263d',
            confettiBlue: '#5aa2f0',
            confettiWhite: '#f0f4f8',
            confettiPink: '#f48fb1',
            confettiYellow: '#f5c451'
        });
    });
});

describe('decided light theme and fonts (ADR-0012, ADR-0016)', () => {
    it('keeps the Vuetify colors of the computer', () => {
        const main = source('desktop-main.ts');
        const light = main.substring(main.indexOf('light: {'), main.indexOf('dark: {', main.indexOf('light: {')));
        const colors = {
            'primary': '#2f4cc0',
            'secondary': '#27306b',
            'success': '#047857',
            'warning': '#f2b134',
            'error': '#c62a2f',
            'background': '#f6f4ee',
            'on-background': '#1b1a2e'
        };

        for (const [name, color] of Object.entries(colors)) {
            expect(light).toContain(`'${name}': '${color}'`);
        }
    });

    it.each(['desktop', 'mobile'])('keeps lime, blue hero and fonts on %s', platform => {
        const look = source(`styles/${platform}/base/_genz.scss`);

        expect(look).toContain('--ebk-lime: #d6f34c;');
        expect(look).toContain('--ebk-on-lime: #1b1a2e;');
        expect(look).toContain('--ebk-hero: #2f4cc0;');
        expect(look).toContain("--ebk-heading-font: 'Fredoka Variable'");
        expect(source(`styles/${platform}/_variable.scss`)).toContain("--ebk-font-family: 'Plus Jakarta Sans Variable'");

        const main = source(`${platform}-main.ts`);

        expect(main).toContain("import '@fontsource-variable/fredoka/wght.css';");
        expect(main).toContain("import '@fontsource-variable/plus-jakarta-sans/wght.css';");
    });

    it.each(['desktop', 'mobile'])('keeps expenses red and incomes green on %s', platform => {
        const amounts = source(`styles/${platform}/amount-color.scss`);

        expect(amounts).toContain('--ebk-amount-color-green: 4, 120, 87;');
        expect(amounts).toContain('--ebk-amount-color-red: 198, 42, 47;');
    });
});
