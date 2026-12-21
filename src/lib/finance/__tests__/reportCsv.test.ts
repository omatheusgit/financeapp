import { describe, expect, test } from 'vitest';

import { buildMonthlyCsv, centavosToDecimalComma } from '@/lib/finance/reportCsv.ts';

const labels = { month: 'Mês', income: 'Entradas', expense: 'Saídas', net: 'Sobra', change: 'Saídas vs mês anterior (%)' };

describe('centavosToDecimalComma', () => {
    test.each([
        ['123456', '1234,56'],
        ['5', '0,05'],
        ['0', '0,00'],
        ['-5', '-0,05'],
        ['-250000', '-2500,00'],
        ['abc', '']
    ])('%s -> %s', (input, expected) => {
        expect(centavosToDecimalComma(input)).toBe(expected);
    });
});

describe('buildMonthlyCsv', () => {
    test('writes a BOM, a header and one line per month with semicolons', () => {
        const csv = buildMonthlyCsv([
            { month: '2026-11', income: '500000', expense: '320000', net: '180000', expenseChangePercent: null },
            { month: '2026-12', income: '500000', expense: '350000', net: '150000', expenseChangePercent: 9.375 }
        ], labels);

        expect(csv.startsWith('\uFEFFMês;Entradas;Saídas;Sobra;')).toBe(true);
        expect(csv.split('\r\n')).toEqual([
            '\uFEFFMês;Entradas;Saídas;Sobra;Saídas vs mês anterior (%)',
            '2026-11;5000,00;3200,00;1800,00;',
            '2026-12;5000,00;3500,00;1500,00;9,4',
            ''
        ]);
    });

    test('guards labels that a spreadsheet would read as a formula', () => {
        expect(buildMonthlyCsv([], { ...labels, month: '=HYPERLINK("x")' })).toContain('"\'=HYPERLINK(""x"")"');
    });
});
