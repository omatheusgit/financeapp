package statementcheck

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/finance/cards"
	"github.com/mayswind/ezbookkeeping/pkg/log"
)

// maxRequestSize bounds the whole multipart body: the file plus the small form fields.
const maxRequestSize = MaxPdfSize + 1<<20

const maxFieldSize = 64

// Response is the body of statement-check.json.
type Response struct {
	Result
	PeriodStart string `json:"periodStart"`
	PeriodEnd   string `json:"periodEnd"`
	// LinesRead is how many purchase and credit lines the parser found in the PDF.
	LinesRead int `json:"linesRead"`
	// PaymentsIgnored is how many payment lines were left out of the comparison.
	PaymentsIgnored int `json:"paymentsIgnored"`
}

// Service runs the check. It never writes anything.
type Service struct {
	Source Source
}

// Default reads through the cards module.
var Default = &Service{Source: CardsSource{Cards: cards.Default}}

// multipartReader is the part of *mime/multipart.Reader the upload parser needs.
type multipartReader interface {
	NextPart() (*multipart.Part, error)
}

type upload struct {
	accountId int64
	year      int
	month     int
	file      []byte
}

// Check compares the statement PDF with the ledger entries of the card for the statement due in
// year/month. The PDF is only read in memory.
func (s *Service) Check(ctx context.Context, uid, accountId int64, year, month int, pdf []byte, loc *time.Location) (*Response, *errs.Error) {
	text, err := ExtractText(bytes.NewReader(pdf), int64(len(pdf)))
	if err != nil {
		return nil, mapPdfError(err)
	}

	period, e := s.Source.Period(ctx, uid, accountId, year, month, loc)
	if e != nil {
		return nil, e
	}

	entries, err := s.Source.Entries(ctx, uid, accountId, period, loc)
	if err != nil {
		return nil, errs.ErrOperationFailed
	}

	all := ResolveYears(ParseLines(text, period.End.Year()), period.Closing)

	payments := 0
	for _, l := range all {
		if l.Kind == KindPayment {
			payments++
		}
	}

	res := Compare(all, entries, DefaultTolerance)

	return &Response{
		Result:          res,
		PeriodStart:     period.Start.Format(dayLayout),
		PeriodEnd:       period.Closing.Format(dayLayout),
		LinesRead:       len(all) - payments,
		PaymentsIgnored: payments,
	}, nil
}

func mapPdfError(err error) *errs.Error {
	switch {
	case errors.Is(err, ErrTooLarge):
		return ErrFileTooLarge
	case errors.Is(err, ErrNotPDF):
		return ErrNotPdf
	case errors.Is(err, ErrNoText):
		return ErrPdfWithoutText
	default:
		return ErrPdfUnreadable
	}
}

// CheckHandler handles POST /api/v1/finance/cards/statement-check.json (multipart: accountId,
// year, month, statement). It is read-only, keeps the PDF in memory and never logs its content.
func CheckHandler(c *core.WebContext) (any, *errs.Error) {
	uid := c.GetCurrentUid()

	media, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || media != "multipart/form-data" {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errors.New("statementcheck: multipart/form-data expected"))
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestSize)

	up, e := readUpload(func() (multipartReader, error) { return c.Request.MultipartReader() })
	if e != nil {
		return nil, e
	}

	loc := time.Local
	if l, lerr := c.GetClientTimezone(); lerr == nil && l != nil {
		loc = l
	}

	res, e := Default.Check(c, uid, up.accountId, up.year, up.month, up.file, loc)
	if e != nil {
		log.Warnf(c, "[statementcheck.CheckHandler] check failed for user \"uid:%d\": %s", uid, e.Message)
		return nil, e
	}

	return res, nil
}

func readUpload(open func() (multipartReader, error)) (*upload, *errs.Error) {
	mr, err := open()
	if err != nil {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(err)
	}

	up := &upload{}
	fields := map[string]string{}
	haveFile := false

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, tooLargeOrInvalid(err)
		}

		switch part.FormName() {
		case "statement":
			if ct := part.Header.Get("Content-Type"); ct != "" {
				m, _, _ := mime.ParseMediaType(ct)
				if m != "application/pdf" && m != "application/octet-stream" && m != "application/x-pdf" {
					return nil, ErrNotPdf
				}
			}
			data, err := io.ReadAll(io.LimitReader(part, MaxPdfSize+1))
			if err != nil {
				return nil, tooLargeOrInvalid(err)
			}
			if len(data) > MaxPdfSize {
				return nil, ErrFileTooLarge
			}
			up.file, haveFile = data, true
		case "accountId", "year", "month":
			data, err := io.ReadAll(io.LimitReader(part, maxFieldSize))
			if err != nil {
				return nil, tooLargeOrInvalid(err)
			}
			fields[part.FormName()] = strings.TrimSpace(string(data))
		}
		_ = part.Close()
	}

	if !haveFile || len(up.file) == 0 {
		return nil, ErrFileMissing
	}

	var perr1, perr2, perr3 error
	up.accountId, perr1 = strconv.ParseInt(fields["accountId"], 10, 64)
	up.year, perr2 = strconv.Atoi(fields["year"])
	up.month, perr3 = strconv.Atoi(fields["month"])

	if perr1 != nil || perr2 != nil || perr3 != nil || up.accountId < 1 ||
		up.year < 2000 || up.year > 9999 || up.month < 1 || up.month > 12 {
		return nil, errs.NewIncompleteOrIncorrectSubmissionError(errors.New("statementcheck: accountId, year and month are required"))
	}

	return up, nil
}

func tooLargeOrInvalid(err error) *errs.Error {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return ErrFileTooLarge
	}
	return errs.NewIncompleteOrIncorrectSubmissionError(errors.New("statementcheck: invalid multipart body"))
}
