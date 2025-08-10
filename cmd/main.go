package main

import (
	"flag"
	"log"
	"robo-advisor/internal/api"
	"robo-advisor/internal/database"
	"robo-advisor/internal/scheduler"
	"robo-advisor/internal/tui"
)

func main() {
	var mode = flag.String("mode", "tui", "Mode to run: 'api' for REST server, 'tui' for terminal UI")
	flag.Parse()

	db, err := database.Init("portfolio.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	scheduler.Start()

	switch *mode {
	case "api":
		log.Println("Starting API server...")
		api.StartServer(db)
	case "tui":
		log.Println("Starting TUI...")
		tui.Start(db)
	default:
		log.Fatal("Invalid mode. Use 'api' or 'tui'")
	}
}