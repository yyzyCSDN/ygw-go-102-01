package main

import (
	"flag"
	"log"

	"tractionpower/internal/config"
)

func main() {
	addr, dir := config.BindFlags(flag.CommandLine)
	flag.Parse()
	cfg := config.Default().WithFlags(*addr, *dir)
	a, err := buildApp(cfg)
	if err != nil {
		log.Fatalf("build app: %v", err)
	}
	defer func() {
		if err := a.records.Close(); err != nil {
			log.Printf("close records: %v", err)
		}
	}()
	srv := NewServer(a, cfg)
	log.Printf("traction power control listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
