package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// DefaultBaseURL is the SGS API of the Central Bank of Brazil.
const DefaultBaseURL = "https://api.bcb.gov.br/dados/serie"

// MaxSpan is the longest period one SGS request may cover (10 years since 26/03/2025).
const MaxSpan = 10*365*24*time.Hour - 24*time.Hour

// Client reads series from the SGS API.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

type sgsItem struct {
	Data  string `json:"data"`
	Valor string `json:"valor"`
}

// Fetch returns the values of a series between two dates (inclusive). An empty period returns
// no rates and no error.
func (c *Client) Fetch(ctx context.Context, series int, from, to time.Time) ([]Rate, error) {
	if to.Before(from) {
		return nil, nil
	}
	if to.Sub(from) > MaxSpan {
		from = to.Add(-MaxSpan)
	}

	url := fmt.Sprintf("%s/bcdata.sgs.%d/dados?formato=json&dataInicial=%s&dataFinal=%s",
		c.BaseURL, series, from.Format("02/01/2006"), to.Format("02/01/2006"))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}

	// SGS answers 404 with an error object when the period has no values (weekend, holiday).
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rates: SGS series %d answered %d", series, resp.StatusCode)
	}

	var items []sgsItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("rates: SGS series %d: %w", series, err)
	}

	rates := make([]Rate, 0, len(items))
	for _, item := range items {
		date, okDate := ParseDate(item.Data)
		parse := ParseValue
		if series == SeriesIpcaMonthly {
			parse = ParseSignedValue
		}
		value, okValue := parse(item.Valor)
		if !okDate || !okValue {
			return nil, fmt.Errorf("rates: SGS series %d: bad item %q=%q", series, item.Data, item.Valor)
		}
		rates = append(rates, Rate{Series: series, RateDate: date, ValueE8: value})
	}

	return rates, nil
}
