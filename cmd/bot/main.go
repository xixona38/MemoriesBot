package main

import (
	"log/slog"
	"os"
)

func main() {
	token, ok := os.LookupEnv("BOT_TOKEN")
	if !ok {
		slog.Error("missing BOT_TOKEN env")
		os.Exit(1)
	}
}
