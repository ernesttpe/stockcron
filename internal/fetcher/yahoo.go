package fetcher

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Quote struct {
	Ticker   string
	Price    float64
	Currency string
}

type OHLCV struct {
	Time   int64   `json:"time"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

// session holds the Yahoo Finance cookie + crumb pair needed since 2023.
type session struct {
	cookie string
	crumb  string
}

func newSession() (*session, error) {
	// Step 1: hit the consent page to get a session cookie.
	req, _ := http.NewRequest("GET", "https://fc.yahoo.com", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get cookie: %w", err)
	}
	resp.Body.Close()

	var cookieParts []string
	for _, c := range resp.Cookies() {
		cookieParts = append(cookieParts, c.Name+"="+c.Value)
	}
	cookie := strings.Join(cookieParts, "; ")

	// Step 2: fetch the crumb.
	req2, _ := http.NewRequest("GET", "https://query1.finance.yahoo.com/v1/test/getcrumb", nil)
	req2.Header.Set("User-Agent", "Mozilla/5.0")
	req2.Header.Set("Cookie", cookie)
	resp2, err := httpClient.Do(req2)
	if err != nil {
		return nil, fmt.Errorf("get crumb: %w", err)
	}
	defer resp2.Body.Close()
	crumbBytes, err := io.ReadAll(resp2.Body)
	if err != nil {
		return nil, fmt.Errorf("read crumb: %w", err)
	}
	crumb := strings.TrimSpace(string(crumbBytes))
	if crumb == "" || crumb == "null" {
		return nil, fmt.Errorf("empty crumb — Yahoo Finance may have changed its auth flow")
	}
	return &session{cookie: cookie, crumb: crumb}, nil
}

type yahooQuoteResponse struct {
	QuoteResponse struct {
		Result []struct {
			Symbol             string  `json:"symbol"`
			RegularMarketPrice float64 `json:"regularMarketPrice"`
			Currency           string  `json:"currency"`
		} `json:"result"`
		Error interface{} `json:"error"`
	} `json:"quoteResponse"`
}

// FetchQuotes retrieves the current price for each ticker from Yahoo Finance.
func FetchQuotes(tickers []string) ([]Quote, error) {
	sess, err := newSession()
	if err != nil {
		return nil, fmt.Errorf("yahoo session: %w", err)
	}

	symbols := strings.Join(tickers, ",")
	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v7/finance/quote?symbols=%s&crumb=%s",
		symbols, sess.crumb,
	)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Cookie", sess.cookie)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch quotes: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var yr yahooQuoteResponse
	if err := json.Unmarshal(body, &yr); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	var quotes []Quote
	for _, r := range yr.QuoteResponse.Result {
		quotes = append(quotes, Quote{
			Ticker:   r.Symbol,
			Price:    r.RegularMarketPrice,
			Currency: r.Currency,
		})
	}

	// Report any tickers that came back with no data.
	found := make(map[string]bool, len(quotes))
	for _, q := range quotes {
		found[q.Ticker] = true
	}
	var missing []string
	for _, t := range tickers {
		if !found[t] {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		return quotes, fmt.Errorf("no data returned for: %s", strings.Join(missing, ", "))
	}
	return quotes, nil
}

type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []float64 `json:"open"`
					High   []float64 `json:"high"`
					Low    []float64 `json:"low"`
					Close  []float64 `json:"close"`
					Volume []float64 `json:"volume"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error interface{} `json:"error"`
	} `json:"chart"`
}

// FetchHistory retrieves historical daily OHLCV data for a ticker.
// rangeParam examples: "1mo", "3mo", "6mo", "1y"
func FetchHistory(ticker, rangeParam string) ([]OHLCV, error) {
	sess, err := newSession()
	if err != nil {
		return nil, fmt.Errorf("yahoo session: %w", err)
	}

	url := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?range=%s&interval=1d&crumb=%s",
		ticker, rangeParam, sess.crumb,
	)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Cookie", sess.cookie)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch history: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read history: %w", err)
	}

	var yr yahooChartResponse
	if err := json.Unmarshal(body, &yr); err != nil {
		return nil, fmt.Errorf("parse history: %w", err)
	}
	if len(yr.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart data for %s", ticker)
	}

	r := yr.Chart.Result[0]
	if len(r.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("no quote data for %s", ticker)
	}
	q := r.Indicators.Quote[0]

	var ohlcv []OHLCV
	for i, ts := range r.Timestamp {
		if i >= len(q.Close) || q.Close[i] == 0 {
			continue
		}
		ohlcv = append(ohlcv, OHLCV{
			Time:   ts,
			Open:   q.Open[i],
			High:   q.High[i],
			Low:    q.Low[i],
			Close:  q.Close[i],
			Volume: q.Volume[i],
		})
	}
	return ohlcv, nil
}
