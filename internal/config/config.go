package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type TelegramConfig struct {
	BotToken  string `yaml:"bot_token"`
	ChannelID string `yaml:"channel_id"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type IndicatorsConfig struct {
	MAShort    int `yaml:"ma_short"`
	MALong     int `yaml:"ma_long"`
	MACDFast   int `yaml:"macd_fast"`
	MACDSlow   int `yaml:"macd_slow"`
	MACDSignal int `yaml:"macd_signal"`
}

type Config struct {
	Tickers    []string         `yaml:"tickers"`
	DBDSN      string           `yaml:"db_dsn"`
	Telegram   TelegramConfig   `yaml:"telegram"`
	Server     ServerConfig     `yaml:"server"`
	Indicators IndicatorsConfig `yaml:"indicators"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %q: %w", path, err)
	}
	if len(cfg.Tickers) == 0 {
		return nil, fmt.Errorf("config %q: no tickers defined", path)
	}
	if cfg.DBDSN == "" {
		return nil, fmt.Errorf("config %q: db_dsn is required", path)
	}
	// Defaults
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Indicators.MAShort == 0 {
		cfg.Indicators.MAShort = 5
	}
	if cfg.Indicators.MALong == 0 {
		cfg.Indicators.MALong = 20
	}
	if cfg.Indicators.MACDFast == 0 {
		cfg.Indicators.MACDFast = 12
	}
	if cfg.Indicators.MACDSlow == 0 {
		cfg.Indicators.MACDSlow = 26
	}
	if cfg.Indicators.MACDSignal == 0 {
		cfg.Indicators.MACDSignal = 9
	}
	return &cfg, nil
}
