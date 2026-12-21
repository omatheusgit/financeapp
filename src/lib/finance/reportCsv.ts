// Builds the CSV of the "Month by month" report. The file is made for Brazilian spreadsheets:
// semicolon separator, decimal comma and a UTF-8 BOM so Excel reads the accents.

export interface MonthlyCsvRow {
    readonly month: string; // yyyy-MM
    readonly income: string; // centavos as an integer string
    readonly expense: string;
    readonly net: string;
    readonly expenseChangePercent: number | null;
}

export interface MonthlyCsvLabels {
    readonly month: string;
    readonly income: string;
    readonly expense: string;
    readonly net: string;
    readonly change: string;
}

const BOM = '\uFEFF';

// "123456" centavos -> "1234,56"; "-5" -> "-0,05". No floats are used for money.
export function centavosToDecimalComma(centavos: string): string {
    const match = /^(-?)(\d+)$/.exec(centavos.trim());

    if (!match) {
        return '';
    }

    const digits = match[2]!.replace(/^0+(?=\d)/, '').padStart(3, '0');

    return `${match[1]}${digits.slice(0, -2)},${digits.slice(-2)}`;
}

// A cell that starts with = + - @ is read as a formula by spreadsheets; text cells are quoted
// and guarded, numbers are written as they are.
function textCell(value: string): string {
    const guarded = /^[=+\-@\t\r]/.test(value) ? `'${value}` : value;

    return /[";\n\r]/.test(guarded) ? `"${guarded.replace(/"/g, '""')}"` : guarded;
}

export function buildMonthlyCsv(rows: readonly MonthlyCsvRow[], labels: MonthlyCsvLabels): string {
    const lines = [[labels.month, labels.income, labels.expense, labels.net, labels.change].map(textCell).join(';')];

    for (const row of rows) {
        const change = row.expenseChangePercent === null ? '' : row.expenseChangePercent.toFixed(1).replace('.', ',');

        lines.push([
            textCell(row.month),
            centavosToDecimalComma(row.income),
            centavosToDecimalComma(row.expense),
            centavosToDecimalComma(row.net),
            change
        ].join(';'));
    }

    return BOM + lines.join('\r\n') + '\r\n';
}
