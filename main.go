package main

import (
	"fmt"
	"github.com/webitel/ai_bots/cmd"
)

//go:generate go run github.com/google/wire/cmd/wire@latest gen ./cmd
func main() {
	fmt.Println("Please enter your gemini")
	if err := cmd.Run(); err != nil {
		fmt.Println(err.Error())
		return
	}
}
