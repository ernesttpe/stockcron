package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"

	"ernmodlab.com/stockcron/internal/config"
	"ernmodlab.com/stockcron/internal/db"
	"ernmodlab.com/stockcron/internal/fetcher"
	"ernmodlab.com/stockcron/internal/indicators"
)

func main() {
	configPath := flag.String("config", "./config.yaml", "path to config file")
	webDir := flag.String("web", "./web", "path to web directory")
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

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, *webDir+"/index.html")
	})

	http.HandleFunc("/api/tickers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg.Tickers)
	})

	http.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		ticker := r.URL.Query().Get("ticker")
		if ticker == "" {
			http.Error(w, "ticker is required", http.StatusBadRequest)
			return
		}
		rangeParam := r.URL.Query().Get("range")
		if rangeParam == "" {
			rangeParam = "3mo"
		}
		ohlcv, err := fetcher.FetchHistory(ticker, rangeParam)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ohlcv)
	})

	http.HandleFunc("/api/indicators", func(w http.ResponseWriter, r *http.Request) {
		ticker := r.URL.Query().Get("ticker")
		if ticker == "" {
			http.Error(w, "ticker is required", http.StatusBadRequest)
			return
		}
		ind := cfg.Indicators
		needed := ind.MACDSlow + ind.MACDSignal + ind.MALong + 5
		closes, err := db.GetClosePrices(database, ticker, needed)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// MA series (newest-first).
		ma5 := indicators.MAValues(closes, ind.MAShort)
		ma20 := indicators.MAValues(closes, ind.MALong)

		// MACD needs oldest-first.
		rev := make([]float64, len(closes))
		for i, v := range closes {
			rev[len(closes)-1-i] = v
		}
		macdResult := indicators.Compute(rev, ind.MACDFast, ind.MACDSlow, ind.MACDSignal)

		result := map[string]interface{}{
			"ma_short": ma5,
			"ma_long":  ma20,
		}
		if macdResult != nil {
			result["macd"] = macdResult.MACD
			result["macd_signal"] = macdResult.Signal
			result["macd_hist"] = macdResult.Hist
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	addr := fmt.Sprintf("0.0.0.0:%d", cfg.Server.Port)
	log.Printf("listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
