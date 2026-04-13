package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"inspection-war-game/internal/clause"
	ilog "inspection-war-game/internal/log"
	"inspection-war-game/internal/server"
)

func main() {
	port := flag.String("port", "8080", "port to listen on")
	flag.Parse()

	// Initialize logger with INFO level
	if err := ilog.Init(ilog.INFO); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to initialize logger:", err)
		os.Exit(1)
	}
	defer ilog.Close()

	ilog.Info("Starting inspection-war-game web server on port %s...", *port)

	// Initialize app state
	db := clause.SeedData(nil)
	server.InitAppState(db)

	srv := server.NewServerWithPort(*port)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
