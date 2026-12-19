import { describe, expect, it } from 'vitest';
import fs from 'node:fs';
import path from 'node:path';

import { BRAND_ACCOUNT_ICONS, BRAND_CATEGORY_ICONS } from '@/consts/brand_icon.ts';
import { ALL_ACCOUNT_ICONS, ALL_CATEGORY_ICONS } from '@/consts/icon.ts';

const BRAND_ID_MIN = 90000;
const BRAND_ID_MAX = 99999;
const ASSET_DIR = path.resolve(__dirname, '../../assets/brands');
const SCSS_FILE = path.resolve(__dirname, '../../styles/brand-icons.scss');

describe.each([
    ['account', BRAND_ACCOUNT_ICONS, ALL_ACCOUNT_ICONS],
    ['category', BRAND_CATEGORY_ICONS, ALL_CATEGORY_ICONS]
] as const)('%s brand icons', (kind, brandIcons, allIcons) => {
    const scss = fs.readFileSync(SCSS_FILE, 'utf-8');

    it('use ids in the reserved range and are registered', () => {
        for (const [id, info] of Object.entries(brandIcons)) {
            const numericId = Number(id);
            expect(numericId).toBeGreaterThanOrEqual(BRAND_ID_MIN);
            expect(numericId).toBeLessThanOrEqual(BRAND_ID_MAX);
            expect(allIcons[id]).toBe(info);
        }
    });

    it('do not reuse upstream ids', () => {
        const upstreamIds = Object.keys(allIcons).filter(id => !(id in brandIcons));
        for (const id of upstreamIds) {
            expect(Number(id)).toBeLessThan(BRAND_ID_MIN);
        }
    });

    it('have unique slugs, an svg file and a css class', () => {
        const slugs = new Set<string>();

        for (const info of Object.values(brandIcons)) {
            expect(info.slug).toMatch(/^[a-z0-9][a-z0-9-]{0,23}$/);
            expect(slugs.has(info.slug)).toBe(false);
            slugs.add(info.slug);

            expect(fs.existsSync(path.join(ASSET_DIR, kind, `${info.slug}.svg`))).toBe(true);
            expect(info.icon).toBe(`ebk-brand-icon ebk-brand-${kind}-${info.slug}`);
            expect(scss).toContain(`.ebk-brand-${kind}-${info.slug} {`);
        }
    });
});
