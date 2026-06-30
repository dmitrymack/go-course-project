package config

import (
	"flag"
	"os"
)

type Config struct {
	ServerAddress  string
	DSN            string
	AccrualAddress string
}

func NewConfig() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.ServerAddress, "a", "localhost:8080", "Input host and port of server")
	flag.StringVar(&cfg.DSN, "d", "", "Input Database DSN")
	flag.StringVar(&cfg.AccrualAddress, "r", "", "Input Accrual system address")

	flag.Parse()

	if envServerAddr := os.Getenv("RUN_ADDRESS"); envServerAddr != "" {
		cfg.ServerAddress = envServerAddr
	}

	if envDSN := os.Getenv("DATABASE_URI"); envDSN != "" {
		cfg.DSN = envDSN
	}

	if envAccrual := os.Getenv("ACCRUAL_SYSTEM_ADDRESS"); envAccrual != "" {
		cfg.AccrualAddress = envAccrual
	}

	return cfg
}
