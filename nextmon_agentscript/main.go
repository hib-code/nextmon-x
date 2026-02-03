package main

import (
	"flag"
	"fmt"
)

func main() {
	reset := flag.Bool("reset", false, "Reset agent config and force first install")
	flag.Parse()

	fmt.Println("🚀 Nexmon Agent starting...")

	cfg := LoadConfig()

	if *reset || cfg.ApiKey == "" {
		fmt.Println("🔑 First install detected")

		cfg.Email = AskForEmail()
		cfg.ServerName = AskForServerName()
		cfg.ApiKey = GenerateAPIKey()

		SaveConfig(cfg)

		err := SendAPIKeyByEmail(cfg)
		if err != nil {
			fmt.Println("❌ Email error:", err)
		} else {
			fmt.Println("📧 API Key sent to email")
		}

		RegisterAgent(cfg)

		fmt.Println("✅ Installation completed")
	} else {
		fmt.Println("✅ Agent already registered")
	}

	StartWebSocket(cfg)
}
