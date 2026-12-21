package statementcheck

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
)

// buildPDF makes a minimal one-page PDF with one text row per line (invented data only).
func buildPDF(lines []string) []byte {
	var content strings.Builder
	content.WriteString("BT /F1 10 Tf\n")
	for i, l := range lines {
		l = strings.NewReplacer(`\`, `\\`, "(", `\(`, ")", `\)`).Replace(l)
		fmt.Fprintf(&content, "1 0 0 1 40 %d Tm (%s) Tj\n", 780-14*i, l)
	}
	content.WriteString("ET")

	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", content.Len(), content.String()),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
	}

	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)

	return b.Bytes()
}

func TestExtractText(t *testing.T) {
	pdf := buildPDF([]string{"FATURA EXEMPLO", "05/03 PADARIA ALFA 12,50", "TOTAL DA FATURA 12,50"})
	text, err := ExtractText(bytes.NewReader(pdf), int64(len(pdf)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"FATURA EXEMPLO", "05/03 PADARIA ALFA 12,50", "TOTAL DA FATURA 12,50"} {
		if !strings.Contains(text, want) {
			t.Errorf("text %q does not contain %q", text, want)
		}
	}
	if strings.Index(text, "FATURA EXEMPLO") > strings.Index(text, "PADARIA") {
		t.Error("rows are out of order")
	}

	lines := ParseLines(text, 2026)
	if len(lines) != 1 || lines[0].Amount != 1250 {
		t.Errorf("parsed lines = %+v", lines)
	}
}

func TestExtractTextErrors(t *testing.T) {
	blank := buildPDF(nil)
	big := append([]byte("%PDF-1.4\n"), make([]byte, MaxPdfSize)...)

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"not a pdf", []byte("hello world, not a pdf"), ErrNotPDF},
		{"empty", nil, ErrNotPDF},
		{"too large", big, ErrTooLarge},
		{"no text layer", blank, ErrNoText},
		{"truncated pdf", []byte("%PDF-1.4\n1 0 obj\n<<"), ErrUnreadable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ExtractText(bytes.NewReader(tc.data), int64(len(tc.data)))
			if err == nil || !strings.Contains(err.Error(), tc.want.Error()) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	if ErrNoText.Error() != "PDF sem camada de texto" {
		t.Error("scanned PDF error text changed")
	}
}

func TestParseLines(t *testing.T) {
	type want struct {
		day, desc string
		amount    int64
		kind      string
		no, total int
	}
	tests := []struct {
		name string
		text string
		want []want
	}{
		{"dd/mm", "05/03 PADARIA ALFA 12,50", []want{{"2026-03-05", "PADARIA ALFA", 1250, KindPurchase, 0, 0}}},
		{"dd/mm/yyyy thousands", "05/03/2026 LOJA BETA 1.234,56", []want{{"2026-03-05", "LOJA BETA", 123456, KindPurchase, 0, 0}}},
		{"dd/mm/yy", "05/03/26 LOJA BETA 9,90", []want{{"2026-03-05", "LOJA BETA", 990, KindPurchase, 0, 0}}},
		{"month abbreviation", "07 MAR CAFE GAMA 8,00\n12 dez Cinema Delta 45,00", []want{
			{"2026-03-07", "CAFE GAMA", 800, KindPurchase, 0, 0},
			{"2026-12-12", "Cinema Delta", 4500, KindPurchase, 0, 0},
		}},
		{"month with year", "07 FEV 2025 LIVRARIA 30,00", []want{{"2025-02-07", "LIVRARIA", 3000, KindPurchase, 0, 0}}},
		{"negative sign", "06/03 ESTORNO LOJA BETA -12,34", []want{{"2026-03-06", "ESTORNO LOJA BETA", -1234, KindPurchase, 0, 0}}},
		{"trailing minus", "06/03 ESTORNO LOJA BETA 12,34-", []want{{"2026-03-06", "ESTORNO LOJA BETA", -1234, KindPurchase, 0, 0}}},
		{"trailing CR", "06/03 ESTORNO LOJA BETA 12,34 CR", []want{{"2026-03-06", "ESTORNO LOJA BETA", -1234, KindPurchase, 0, 0}}},
		{"R$ prefix", "06/03 LOJA BETA R$ 1.000,00", []want{{"2026-03-06", "LOJA BETA", 100000, KindPurchase, 0, 0}}},
		{"dash in description is not a sign", "06/03 LOJA - CENTRO 20,00", []want{{"2026-03-06", "LOJA - CENTRO", 2000, KindPurchase, 0, 0}}},
		{"PARC marker", "10/03 MOVEIS DELTA PARC 03/10 150,00", []want{{"2026-03-10", "MOVEIS DELTA", 15000, KindPurchase, 3, 10}}},
		{"PARCELA de", "10/03 MOVEIS DELTA PARCELA 3 DE 10 150,00", []want{{"2026-03-10", "MOVEIS DELTA", 15000, KindPurchase, 3, 10}}},
		{"bare installment is not a date", "10/03 MOVEIS DELTA 03/10 150,00", []want{{"2026-03-10", "MOVEIS DELTA", 15000, KindPurchase, 3, 10}}},
		{"bare marker that is not an installment", "10/03 FESTA 25/12 40,00", []want{{"2026-03-10", "FESTA 25/12", 4000, KindPurchase, 0, 0}}},
		{"payment", "02/03 PAGAMENTO RECEBIDO -500,00", []want{{"2026-03-02", "PAGAMENTO RECEBIDO", -50000, KindPayment, 0, 0}}},
		{"ignored lines", "Total da fatura 1.000,00\nSALDO ANTERIOR 10,00\n01/03 TOTAL COMPRAS 10,00\nPagamento minimo 100,00\nVencimento 10/04/2026\nrandom text", nil},
		{"invalid date", "31/02 LOJA 10,00\n45/13 LOJA 10,00", nil},
		{"no amount", "05/03 LOJA SEM VALOR", nil},
		{"spaces and nbsp", "  05/03\u00a0\u00a0PADARIA   ALFA   12,50  ", []want{{"2026-03-05", "PADARIA ALFA", 1250, KindPurchase, 0, 0}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseLines(tc.text, 2026)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d lines %+v, want %d", len(got), got, len(tc.want))
			}
			for i, w := range tc.want {
				g := got[i]
				if g.Day != w.day || g.Description != w.desc || g.Amount != w.amount || g.Kind != w.kind ||
					g.InstallmentNo != w.no || g.InstallmentTotal != w.total {
					t.Errorf("line %d = %+v, want %+v", i, g, w)
				}
			}
		})
	}
}

func TestResolveYears(t *testing.T) {
	lines := ParseLines("28/12 LOJA A 10,00\n03/01 LOJA B 20,00\n05/01/2026 LOJA C 30,00", 2026)
	closing := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	got := ResolveYears(lines, closing)
	days := []string{got[0].Day, got[1].Day, got[2].Day}
	want := []string{"2025-12-28", "2026-01-03", "2026-01-05"}
	for i := range want {
		if days[i] != want[i] {
			t.Errorf("days = %v, want %v", days, want)
		}
	}
}

func day(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }

func line(m time.Month, d int, desc string, amount int64) Line {
	return Line{Date: day(m, d), Day: day(m, d).Format(dayLayout), Description: desc, Amount: amount, Kind: KindPurchase}
}

func entry(id string, m time.Month, d int, desc string, amount int64) Entry {
	return NewEntry(id, day(m, d), amount, desc)
}

func ids(es []Entry) []string {
	out := []string{}
	for _, e := range es {
		out = append(out, e.ID)
	}
	return out
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name                            string
		lines                           []Line
		entries                         []Entry
		matched, missing, extra, mismat int
		stmtTotal, appTotal             int64
	}{
		{
			name:    "exact match",
			lines:   []Line{line(3, 5, "PADARIA ALFA", 1250)},
			entries: []Entry{entry("1", 3, 5, "padaria alfa", 1250)},
			matched: 1, stmtTotal: 1250, appTotal: 1250,
		},
		{
			name:    "date within 3 days matches, 4 days does not",
			lines:   []Line{line(3, 5, "LOJA BETA", 1000), line(3, 10, "LOJA GAMA", 2000)},
			entries: []Entry{entry("1", 3, 8, "", 1000), entry("2", 3, 14, "", 2000)},
			matched: 1, missing: 1, extra: 1, stmtTotal: 3000, appTotal: 3000,
		},
		{
			name:    "missing and extra",
			lines:   []Line{line(3, 5, "LOJA BETA", 1000)},
			entries: []Entry{entry("1", 3, 6, "OUTRA COISA", 777)},
			missing: 1, extra: 1, stmtTotal: 1000, appTotal: 777,
		},
		{
			name:    "duplicate coffee: two lines, two entries",
			lines:   []Line{line(3, 5, "CAFE DELTA", 900), line(3, 5, "CAFE DELTA", 900)},
			entries: []Entry{entry("1", 3, 5, "cafe", 900), entry("2", 3, 5, "cafe", 900)},
			matched: 2, stmtTotal: 1800, appTotal: 1800,
		},
		{
			name:    "duplicate coffee: two lines, one entry",
			lines:   []Line{line(3, 5, "CAFE DELTA", 900), line(3, 5, "CAFE DELTA", 900)},
			entries: []Entry{entry("1", 3, 5, "cafe", 900)},
			matched: 1, missing: 1, stmtTotal: 1800, appTotal: 900,
		},
		{
			name:    "duplicate coffee: one line, two entries",
			lines:   []Line{line(3, 5, "CAFE DELTA", 900)},
			entries: []Entry{entry("1", 3, 5, "cafe", 900), entry("2", 3, 5, "cafe", 900)},
			matched: 1, extra: 1, stmtTotal: 900, appTotal: 1800,
		},
		{
			name:    "refund matches a negative entry",
			lines:   []Line{line(3, 6, "ESTORNO LOJA BETA", -1234)},
			entries: []Entry{entry("1", 3, 6, "estorno", -1234)},
			matched: 1, stmtTotal: -1234, appTotal: -1234,
		},
		{
			name:    "refund does not match an expense of the same size",
			lines:   []Line{line(3, 6, "ESTORNO LOJA BETA", -1234)},
			entries: []Entry{entry("1", 3, 6, "loja beta", 1234)},
			missing: 1, extra: 1, stmtTotal: -1234, appTotal: 1234,
		},
		{
			name: "installments of different months with same amount stay separate",
			lines: []Line{
				{Date: day(3, 10), Description: "MOVEIS DELTA", Amount: 15000, Kind: KindPurchase, InstallmentNo: 3, InstallmentTotal: 10},
			},
			entries: []Entry{entry("1", 3, 10, "Moveis Delta 3/10", 15000), entry("2", 2, 10, "Moveis Delta 2/10", 15000)},
			matched: 1, extra: 1, stmtTotal: 15000, appTotal: 30000,
		},
		{
			name:    "amount mismatch with similar description",
			lines:   []Line{line(3, 5, "SUPERMERCADO ZETA", 10500)},
			entries: []Entry{entry("1", 3, 5, "supermercado zeta", 10000)},
			mismat:  1, stmtTotal: 10500, appTotal: 10000,
		},
		{
			name:    "different amount and different description is not a mismatch",
			lines:   []Line{line(3, 5, "SUPERMERCADO ZETA", 10500)},
			entries: []Entry{entry("1", 3, 5, "farmacia", 10000)},
			missing: 1, extra: 1, stmtTotal: 10500, appTotal: 10000,
		},
		{
			name:    "payment lines are ignored",
			lines:   []Line{{Date: day(3, 2), Description: "PAGAMENTO RECEBIDO", Amount: -50000, Kind: KindPayment}, line(3, 5, "LOJA", 100)},
			entries: []Entry{entry("1", 3, 5, "loja", 100)},
			matched: 1, stmtTotal: 100, appTotal: 100,
		},
		{
			name:      "empty",
			stmtTotal: 0, appTotal: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := Compare(tc.lines, tc.entries, DefaultTolerance)
			if len(r.Matched) != tc.matched || len(r.MissingInApp) != tc.missing || len(r.ExtraInApp) != tc.extra || len(r.AmountMismatch) != tc.mismat {
				t.Fatalf("matched=%d missing=%d extra=%d mismatch=%d, want %d %d %d %d",
					len(r.Matched), len(r.MissingInApp), len(r.ExtraInApp), len(r.AmountMismatch), tc.matched, tc.missing, tc.extra, tc.mismat)
			}
			if r.StatementTotal != tc.stmtTotal || r.AppTotal != tc.appTotal || r.Difference != tc.stmtTotal-tc.appTotal {
				t.Errorf("totals = %d/%d/%d", r.StatementTotal, r.AppTotal, r.Difference)
			}
		})
	}
}

func TestCompareEachEntryMatchedOnce(t *testing.T) {
	lines := []Line{line(3, 5, "CAFE DELTA", 900), line(3, 6, "CAFE DELTA", 900), line(3, 7, "CAFE DELTA", 900)}
	entries := []Entry{entry("a", 3, 5, "cafe delta", 900), entry("b", 3, 7, "cafe delta", 900)}
	r := Compare(lines, entries, DefaultTolerance)

	seen := map[string]bool{}
	for _, m := range r.Matched {
		if seen[m.Entry.ID] {
			t.Fatalf("entry %s matched twice", m.Entry.ID)
		}
		seen[m.Entry.ID] = true
	}
	if len(r.Matched) != 2 || len(r.MissingInApp) != 1 || len(r.ExtraInApp) != 0 {
		t.Errorf("result = %+v", r)
	}
}

func TestCompareDescriptionIsOnlyTiebreaker(t *testing.T) {
	// Same amount, same distance: the similar description wins. A closer date beats a better name.
	lines := []Line{line(3, 10, "POSTO ALFA", 5000)}
	entries := []Entry{entry("far-similar", 3, 12, "posto alfa", 5000), entry("near-other", 3, 11, "mercado", 5000)}
	r := Compare(lines, entries, DefaultTolerance)
	if len(r.Matched) != 1 || r.Matched[0].Entry.ID != "near-other" {
		t.Fatalf("closest date should win: %+v", r.Matched)
	}

	entries = []Entry{entry("a", 3, 11, "mercado", 5000), entry("b", 3, 9, "posto alfa", 5000)}
	r = Compare(lines, entries, DefaultTolerance)
	if len(r.Matched) != 1 || r.Matched[0].Entry.ID != "b" {
		t.Fatalf("similarity should break the tie: %+v", r.Matched)
	}
	if got := ids(r.ExtraInApp); len(got) != 1 || got[0] != "a" {
		t.Errorf("extra = %v", got)
	}
}

func TestCompareAmountTolerance(t *testing.T) {
	lines := []Line{line(3, 5, "LOJA", 1001)}
	entries := []Entry{entry("1", 3, 5, "", 1000)}
	if r := Compare(lines, entries, Tolerance{Days: 3, Cents: 1}); len(r.Matched) != 1 {
		t.Errorf("1 cent tolerance should match: %+v", r)
	}
	if r := Compare(lines, entries, DefaultTolerance); len(r.Matched) != 0 {
		t.Errorf("zero tolerance should not match")
	}
}

type fakeSource struct {
	entries []Entry
	err     *errs.Error
}

func (f fakeSource) Period(_ context.Context, _, _ int64, year, month int, loc *time.Location) (cards.Period, *errs.Error) {
	if f.err != nil {
		return cards.Period{}, f.err
	}
	return cards.StatementPeriod(25, 5, year, time.Month(month), loc), nil
}

func (f fakeSource) Entries(context.Context, int64, int64, cards.Period, *time.Location) ([]Entry, error) {
	return f.entries, nil
}

func TestServiceCheck(t *testing.T) {
	pdf := buildPDF([]string{
		"Fatura exemplo",
		"02/03 PAGAMENTO RECEBIDO -500,00",
		"10/03 PADARIA ALFA 12,50",
		"11/03 MOVEIS DELTA PARC 03/10 150,00",
		"12/03 ESTORNO LOJA BETA 20,00 CR",
		"Total da fatura 142,50",
	})
	svc := &Service{Source: fakeSource{entries: []Entry{
		entry("1", 3, 10, "padaria", 1250),
		entry("2", 3, 12, "estorno loja beta", -2000),
		entry("3", 3, 15, "outra", 999),
	}}}

	res, e := svc.Check(context.Background(), 1, 10, 2026, 4, pdf, time.UTC)
	if e != nil {
		t.Fatal(e.Message)
	}
	if len(res.Matched) != 2 || len(res.MissingInApp) != 1 || len(res.ExtraInApp) != 1 {
		t.Errorf("result = %+v", res)
	}
	if res.MissingInApp[0].InstallmentNo != 3 || res.LinesRead != 3 || res.PaymentsIgnored != 1 {
		t.Errorf("missing=%+v lines=%d payments=%d", res.MissingInApp, res.LinesRead, res.PaymentsIgnored)
	}
	if res.PeriodStart != "2026-02-26" || res.PeriodEnd != "2026-03-25" {
		t.Errorf("period = %s..%s", res.PeriodStart, res.PeriodEnd)
	}

	if _, e := svc.Check(context.Background(), 1, 10, 2026, 4, []byte("not a pdf at all"), time.UTC); e != ErrNotPdf {
		t.Errorf("err = %v", e)
	}
	if _, e := svc.Check(context.Background(), 1, 10, 2026, 4, buildPDF(nil), time.UTC); e != ErrPdfWithoutText {
		t.Errorf("err = %v", e)
	}
	bad := &Service{Source: fakeSource{err: errs.ErrAccountNotFound}}
	if _, e := bad.Check(context.Background(), 1, 10, 2026, 4, pdf, time.UTC); e != errs.ErrAccountNotFound {
		t.Errorf("err = %v", e)
	}
}

func multipartBody(t *testing.T, fields map[string]string, file []byte, fileCT string) *multipart.Reader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if file != nil {
		h := make(map[string][]string)
		h["Content-Disposition"] = []string{`form-data; name="statement"; filename="x.pdf"`}
		if fileCT != "" {
			h["Content-Type"] = []string{fileCT}
		}
		pw, _ := w.CreatePart(h)
		_, _ = pw.Write(file)
	}
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	mr, err := req.MultipartReader()
	if err != nil {
		t.Fatal(err)
	}
	return mr
}

func TestReadUpload(t *testing.T) {
	ok := map[string]string{"accountId": "12", "year": "2026", "month": "4"}
	read := func(mr *multipart.Reader) (*upload, *errs.Error) {
		return readUpload(func() (multipartReader, error) { return mr, nil })
	}

	up, e := read(multipartBody(t, ok, []byte("%PDF-1.4 x"), "application/pdf"))
	if e != nil || up.accountId != 12 || up.year != 2026 || up.month != 4 || string(up.file) != "%PDF-1.4 x" {
		t.Fatalf("up=%+v e=%v", up, e)
	}

	if _, e := read(multipartBody(t, ok, nil, "")); e != ErrFileMissing {
		t.Errorf("missing file: %v", e)
	}
	if _, e := read(multipartBody(t, ok, []byte("<html>"), "text/html")); e != ErrNotPdf {
		t.Errorf("wrong content type: %v", e)
	}
	if _, e := read(multipartBody(t, ok, make([]byte, MaxPdfSize+1), "application/pdf")); e != ErrFileTooLarge {
		t.Errorf("too large: %v", e)
	}
	for _, bad := range []map[string]string{
		{"year": "2026", "month": "4"},
		{"accountId": "12", "year": "2026", "month": "13"},
		{"accountId": "x", "year": "2026", "month": "4"},
	} {
		if _, e := read(multipartBody(t, bad, []byte("%PDF-1.4"), "")); e == nil {
			t.Errorf("fields %v should be rejected", bad)
		}
	}
}
