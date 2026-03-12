package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"ernmodlab.com/stockcron/internal/config"
	"ernmodlab.com/stockcron/internal/db"
	"ernmodlab.com/stockcron/internal/fetcher"
	"ernmodlab.com/stockcron/internal/indicators"
	"ernmodlab.com/stockcron/internal/notify"
)

func main() {
	configPath := flag.String("config", "./config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	database, err := db.Open(cfg.DBDSN)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer database.Close()

	quotes, err := fetcher.FetchQuotes(cfg.Tickers)
	if err != nil {
		// Log fetch errors but continue — partial results are still stored.
		log.Printf("warning: %v", err)
	}

	if len(quotes) == 0 {
		log.Println("no quotes fetched; nothing to store")
		os.Exit(1)
	}

	if err := db.InsertQuotes(database, quotes); err != nil {
		log.Fatalf("insert quotes: %v", err)
	}

	for _, q := range quotes {
		fmt.Printf("%-6s  %.4f %s\n", q.Ticker, q.Price, q.Currency)
	}
	log.Printf("stored %d quote(s)", len(quotes))

	ind := cfg.Indicators
	// Fetch enough history for MACD + MA cross detection.
	needed := ind.MACDSlow + ind.MACDSignal + ind.MALong + 5

	for _, q := range quotes {
		// GetClosePrices returns newest-first.
		closes, err := db.GetClosePrices(database, q.Ticker, needed)
		if err != nil {
			log.Printf("get closes for %s: %v", q.Ticker, err)
			continue
		}
		if len(closes) < ind.MALong+1 {
			continue // not enough history yet
		}

		// MA Golden/Death Cross (newest-first slice).
		if sig, ok := indicators.CrossSignal(closes, ind.MAShort, ind.MALong); ok {
			label := "Golden Cross 📈"
			if sig == indicators.Death {
				label = "Death Cross 📉"
			}
			msg := fmt.Sprintf("[%s] %s — MA%d crossed MA%d at %.2f %s",
				q.Ticker, label, ind.MAShort, ind.MALong, q.Price, q.Currency)
			log.Println("ALERT:", msg)
			sendAlert(cfg, msg)
		}

		// Reverse to oldest-first for MACD computation.
		rev := reversed(closes)
		if sig, ok := indicators.MACDCrossSignal(rev, ind.MACDFast, ind.MACDSlow, ind.MACDSignal); ok {
			label := "MACD Bullish Cross 📈"
			if sig == indicators.Death {
				label = "MACD Bearish Cross 📉"
			}
			msg := fmt.Sprintf("[%s] %s — price %.2f %s", q.Ticker, label, q.Price, q.Currency)
			log.Println("ALERT:", msg)
			sendAlert(cfg, msg)
		}
	}
}

func sendAlert(cfg *config.Config, msg string) {
	if cfg.Telegram.BotToken == "" {
		return
	}
	if err := notify.Send(cfg.Telegram.BotToken, cfg.Telegram.ChannelID, msg); err != nil {
		log.Printf("telegram: %v", err)
	}
}

func reversed(s []float64) []float64 {
	r := make([]float64, len(s))
	for i, v := range s {
		r[len(s)-1-i] = v
	}
	return r
}
