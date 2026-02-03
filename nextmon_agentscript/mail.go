package main

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendAPIKeyByEmail(cfg Config) error {
	from := os.Getenv("GMAIL_USER")
	pass := os.Getenv("GMAIL_APP_PASSWORD")

	if from == "" || pass == "" {
		return fmt.Errorf("GMAIL_USER or GMAIL_APP_PASSWORD not set")
	}

	to := []string{cfg.Email}

	msg := []byte(
		"Subject: Nexmon Agent Installed\r\n" +
			"\r\n" +
			"Hello,\n\n" +
			"Your Nexmon API Key:\n\n" +
			cfg.ApiKey +
			"\n\nKeep it secret.\n",
	)

	auth := smtp.PlainAuth("", from, pass, "smtp.gmail.com")

	return smtp.SendMail(
		"smtp.gmail.com:587",
		auth,
		from,
		to,
		msg,
	)
}
