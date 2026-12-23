package main

import (
	"errors"
	"io/fs"
	"log"

	"github.com/JosePintos/tora/apps/api/internal/platform/app"
	"github.com/joho/godotenv"
)

func main() {
	// A missing .env is normal: in production the settings come from the
	// environment. Any other error means the file exists but can't be used.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Printf("failed to load .env: %v", err)
	}
	app := app.New()
	app.Run()
}
