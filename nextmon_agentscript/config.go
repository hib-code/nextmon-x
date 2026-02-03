package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	ApiKey     string `json:"api_key"`
	Email      string `json:"email"`
	ServerName string `json:"server_name"`
	ApiURL     string `json:"api_url"`
	WsURL      string `json:"ws_url"`
}

var configFile = "agent_config.json"

func LoadConfig() Config {
	file, err := os.ReadFile(configFile)
	if err != nil {
		return Config{
			ApiURL: "https://monitor.local/api",
			WsURL:  "wss://monitor.local/ws/agent",
		}
	}
	var cfg Config
	json.Unmarshal(file, &cfg)
	return cfg
}

func SaveConfig(cfg Config) {
	data, _ := json.MarshalIndent(cfg, "", "  ")
	os.WriteFile(configFile, data, 0600)
}