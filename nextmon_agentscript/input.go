package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func AskForEmail() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("📧 Enter your email: ")
	email, _ := reader.ReadString('\n')
	return strings.TrimSpace(email)
}

func AskForServerName() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("🖥️ Enter server name: ")
	name, _ := reader.ReadString('\n')
	return strings.TrimSpace(name)
}
