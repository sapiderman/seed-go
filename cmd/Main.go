package main

import (
	"fmt"
	"log/slog"

	"github.com/sapiderman/seed-go/internal"
	"github.com/sapiderman/seed-go/internal/logger"
)

var (
	spashScreen = `
	SERVER UP
	
	golang seed-go
	https://github.com/sapiderman/seed-go/blob/master/README.md
	`
)

func init() {
	fmt.Println(spashScreen)
	logger.Setup()
	slog.Info("intializing")
}

// Main entry point
func main() {

	// start server
	internal.StartServer()
}
