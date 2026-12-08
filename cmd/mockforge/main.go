package main

import (
	"fmt"
	"os"

	"github.com/aleksander.kopton/mockforge/internal/config"
)

func main() {
	cfg, err := config.Load("examples/basic.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("MockForge configuration loaded: host=%s port=%d endpoints=%d\n", cfg.Server.Host, cfg.Server.Port, len(cfg.Endpoints))
}
