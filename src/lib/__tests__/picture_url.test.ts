import { describe, expect, test } from 'vitest';

import { toAppPictureUrl } from '../picture_url.ts';

describe('toAppPictureUrl', () => {
    test('drops the configured server address', () => {
        expect(toAppPictureUrl('http://localhost:8080/pictures/12.jpg?token=a.b')).toBe('pictures/12.jpg?token=a.b');
        expect(toAppPictureUrl('https://host.example/app/pictures/12.png')).toBe('pictures/12.png');
    });

    test('keeps anything else', () => {
        expect(toAppPictureUrl('pictures/12.jpg')).toBe('pictures/12.jpg');
        expect(toAppPictureUrl('blob:abc')).toBe('blob:abc');
    });
});
