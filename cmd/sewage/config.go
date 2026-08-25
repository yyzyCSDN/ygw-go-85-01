package main

import (
	"flag"
	"os"
)

type Config struct {
	Addr          string
	DataDir       string
	StartLevel    float64
	StopLevel     float64
	OverflowLevel float64
	RecordLimit   int64
}

func loadConfig() Config {
	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8090", "listen address")
	flag.StringVar(&cfg.DataDir, "dir", "./data", "data directory")
	flag.Float64Var(&cfg.StartLevel, "start", 3.5, "pump start threshold")
	flag.Float64Var(&cfg.StopLevel, "stop", 1.5, "pump stop threshold")
	flag.Float64Var(&cfg.OverflowLevel, "overflow", 4.5, "overflow threshold")
	flag.Int64Var(&cfg.RecordLimit, "record-limit", 4096, "record rotation size")
	flag.Parse()
	if value := os.Getenv("SEWAGE_ADDR"); value != "" {
		cfg.Addr = value
	}
	if value := os.Getenv("SEWAGE_DATA_DIR"); value != "" {
		cfg.DataDir = value
	}
	return cfg
}
