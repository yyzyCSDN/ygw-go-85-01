package main

import (
	"log"
	"time"
)

func main() {
	cfg := loadConfig()
	system := buildSystem(cfg)
	yard := NewYard(system)
	go func() {
		for {
			yard.Simulate()
			time.Sleep(5 * time.Second)
		}
	}()
	server := newServer(system)
	log.Printf("sewage pump control listening on %s", cfg.Addr)
	if err := server.Serve(cfg.Addr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
