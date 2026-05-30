package main

import (
	"fmt"
	"log"
	"os"

	"github.com/selcukmart/sealed-panel/internal/config"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Sealed Panel starting on port %d\n", cfg.Server.Port)
	fmt.Printf("Encryption: %s + %s\n", cfg.Encryption.Primary, cfg.Encryption.Secondary)
	fmt.Printf("Seal threshold: %d of %d\n", cfg.Seal.Threshold, cfg.Seal.TotalShares)
	fmt.Printf("VPN required: %v\n", cfg.Security.VPNRequired)
	fmt.Printf("Auto-vanish default TTL: %s\n", cfg.Security.AutoVanishDefaultTTL)

	if cfg.Security.LogUserActivity {
		fmt.Println("WARNING: User activity logging is enabled. This is against zero-knowledge principles.")
		os.Exit(1)
	}

	fmt.Println("Sealed Panel is ready.")
	// TODO: Start HTTP server
}
