package indicators

// EMA computes an exponential moving average series.
// prices[0] is the OLDEST value (chronological order).
// Returns nil if there are fewer than `period` prices.
func EMA(prices []float64, period int) []float64 {
	if len(prices) < period {
		return nil
	}
	k := 2.0 / float64(period+1)
	result := make([]float64, len(prices)-period+1)
	// Seed with SMA of the first `period` values.
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += prices[i]
	}
	result[0] = sum / float64(period)
	for i := 1; i < len(result); i++ {
		result[i] = prices[period-1+i]*k + result[i-1]*(1-k)
	}
	return result
}

// MACDResult holds the computed MACD indicator series (oldest-first).
type MACDResult struct {
	MACD   []float64
	Signal []float64
	Hist   []float64
}

// Compute calculates the MACD line, signal line, and histogram.
// prices must be oldest-first with enough data points (slow+signal minimum).
func Compute(prices []float64, fast, slow, signal int) *MACDResult {
	emaFast := EMA(prices, fast)
	emaSlow := EMA(prices, slow)
	if emaFast == nil || emaSlow == nil {
		return nil
	}

	// emaSlow is shorter — trim emaFast to align.
	emaFast = emaFast[len(emaFast)-len(emaSlow):]

	macdLine := make([]float64, len(emaSlow))
	for i := range macdLine {
		macdLine[i] = emaFast[i] - emaSlow[i]
	}

	sigLine := EMA(macdLine, signal)
	if sigLine == nil {
		return nil
	}

	// Trim macdLine to match sigLine length.
	macdLine = macdLine[len(macdLine)-len(sigLine):]

	hist := make([]float64, len(sigLine))
	for i := range hist {
		hist[i] = macdLine[i] - sigLine[i]
	}
	return &MACDResult{MACD: macdLine, Signal: sigLine, Hist: hist}
}

// MACDCrossSignal detects if the MACD line just crossed the signal line.
// prices must be oldest-first.
// Returns (Golden=bullish, Death=bearish, None) and a bool indicating a cross occurred.
func MACDCrossSignal(prices []float64, fast, slow, signal int) (Signal, bool) {
	res := Compute(prices, fast, slow, signal)
	if res == nil || len(res.MACD) < 2 {
		return None, false
	}
	n := len(res.MACD)
	prev := res.MACD[n-2] - res.Signal[n-2]
	curr := res.MACD[n-1] - res.Signal[n-1]

	if prev <= 0 && curr > 0 {
		return Golden, true
	}
	if prev >= 0 && curr < 0 {
		return Death, true
	}
	return None, false
}
