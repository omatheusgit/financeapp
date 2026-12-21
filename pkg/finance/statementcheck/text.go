package statementcheck

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// MaxPdfSize is the largest statement file accepted, in bytes.
const MaxPdfSize = 10 << 20

var (
	// ErrTooLarge is returned for a file over MaxPdfSize.
	ErrTooLarge = errors.New("statementcheck: file is larger than 10 MB")
	// ErrNotPDF is returned when the content does not start with a PDF header.
	ErrNotPDF = errors.New("statementcheck: not a PDF file")
	// ErrNoText is returned for a PDF without a text layer (for example a scan).
	ErrNoText = errors.New("PDF sem camada de texto")
	// ErrUnreadable is returned when the PDF structure cannot be parsed (corrupt or encrypted).
	ErrUnreadable = errors.New("statementcheck: PDF cannot be read")
)

// ExtractText returns the text layer of a PDF, one line per visual row, pages in order.
// It runs entirely in memory with a pure Go reader; nothing is written or sent anywhere.
func ExtractText(r io.ReaderAt, size int64) (text string, err error) {
	if size > MaxPdfSize {
		return "", ErrTooLarge
	}
	if size < 8 {
		return "", ErrNotPDF
	}

	head := make([]byte, 1024)
	n, _ := r.ReadAt(head, 0)
	if !strings.Contains(string(head[:n]), "%PDF-") {
		return "", ErrNotPDF
	}

	// The library can panic on malformed files.
	defer func() {
		if rec := recover(); rec != nil {
			text, err = "", fmt.Errorf("%w: %v", ErrUnreadable, rec)
		}
	}()

	reader, rerr := pdf.NewReader(r, size)
	if rerr != nil {
		return "", fmt.Errorf("%w: %v", ErrUnreadable, rerr)
	}

	var out strings.Builder

	for i := 1; i <= reader.NumPage(); i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}

		rows, perr := page.GetTextByRow()
		if perr != nil {
			return "", fmt.Errorf("%w: %v", ErrUnreadable, perr)
		}

		// Rows come in content order; present them top to bottom.
		sort.SliceStable(rows, func(a, b int) bool { return rows[a].Position > rows[b].Position })

		for _, row := range rows {
			line := joinRow(row.Content)
			if line != "" {
				out.WriteString(line)
				out.WriteByte('\n')
			}
		}
	}

	if strings.TrimSpace(out.String()) == "" {
		return "", ErrNoText
	}

	return out.String(), nil
}

// joinRow joins the fragments of a row left to right, adding a space where there is a gap.
func joinRow(texts pdf.TextHorizontal) string {
	items := make([]pdf.Text, len(texts))
	copy(items, texts)
	sort.SliceStable(items, func(a, b int) bool { return items[a].X < items[b].X })

	var sb strings.Builder
	var endX float64

	for i, t := range items {
		if t.S == "" {
			continue
		}
		if i > 0 && sb.Len() > 0 {
			gap := t.X - endX
			if gap > 0.5 || (t.W == 0 && gap > -0.5) {
				if !strings.HasSuffix(sb.String(), " ") && !strings.HasPrefix(t.S, " ") {
					sb.WriteByte(' ')
				}
			}
		}
		sb.WriteString(t.S)
		endX = t.X + t.W
	}

	return strings.TrimSpace(sb.String())
}
