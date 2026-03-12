package indicators

// Signal represents a detected crossover event.
type Signal int

const (
	None   Signal = 0
	Golden Signal = 1  // short MA crossed above long MA (bullish)
	Death  Signal = -1 // short MA crossed below long MA (bearish)
)

// MA computes a simple moving average over the first `period` values.
// prices[0] is the newest value. Returns a single averaged value or 0.
func ma(prices []float64, period int) (float64, bool) {
	if len(prices) < period {
		return 0, false
	}
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += prices[i]
	}
	return sum / float64(period), true
}

// MAValues computes a moving average series for the given period.
// Input prices[0] is the newest; output[0] corresponds to the latest MA value.
func MAValues(prices []float64, period int) []float64 {
	if len(prices) < period {
		return nil
	}
	result := make([]float64, len(prices)-period+1)
	for i := range result {
		sum := 0.0
		for j := 0; j < period; j++ {
			sum += prices[i+j]
		}
		result[i] = sum / float64(period)
	}
	return result
}

// CrossSignal detects a Golden Cross or Death Cross on the latest bar.
// prices[0] is the newest price. Returns (signal, true) when a cross just occurred.
func CrossSignal(prices []float64, short, long int) (Signal, bool) {
	// Need at least long+1 prices to compare current vs previous MA values.
	if len(prices) < long+1 {
		return None, false
	}

	maShortNow, ok1 := ma(prices[:short], short)
	maLongNow, ok2 := ma(prices[:long], long)
	maShortPrev, ok3 := ma(prices[1:short+1], short)
	maLongPrev, ok4 := ma(prices[1:long+1], long)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return None, false
	}

	curr := maShortNow - maLongNow
	prev := maShortPrev - maLongPrev

	if prev <= 0 && curr > 0 {
		return Golden, true
	}
	if prev >= 0 && curr < 0 {
		return Death, true
	}
	return None, false
}
