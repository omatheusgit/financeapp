export type CategoryTone = 'primary' | 'slate' | 'accent';

// Rule 50/30/20: half of the badges use the main color, 30% the neutral slate, 20% the accent.
export function getCategoryTone(key: string | number | undefined | null): CategoryTone {
    const text = String(key ?? '');
    let hash = 0;

    for (let i = 0; i < text.length; i++) {
        hash = (hash * 31 + text.charCodeAt(i)) >>> 0;
    }

    const slot = hash % 10;
    return slot < 5 ? 'primary' : slot < 8 ? 'slate' : 'accent';
}
