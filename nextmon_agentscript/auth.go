package main

import (
	"crypto/rand"
	"encoding/hex"
)

func GenerateAPIKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "nexmon_" + hex.EncodeToString(b)
}