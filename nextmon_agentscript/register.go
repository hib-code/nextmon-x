package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func RegisterAgent(cfg Config) {
	body := map[string]string{
		"name": cfg.ServerName,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", cfg.ApiURL+"/agents/register", bytes.NewBuffer(jsonBody))
	req.Header.Set("Authorization", "Bearer "+cfg.ApiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	client.Do(req)
}