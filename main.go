package main

import (
	"local-launches/internal/config"
	"local-launches/internal/health"
	"local-launches/internal/spaceflightnow"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	// Check for health-check command
	if len(os.Args) > 1 && os.Args[1] == "check" {
		health.CheckAndExit(config.GetPort())
	}

	settings := config.MustGet()

	// Docker health check endpoint.
	health.Register(http.DefaultServeMux)

	dataReady := make(chan struct{})

	go updateLaunchesPeriodically(settings.Refresh, dataReady)

	// Wait here for the first fetch to complete before starting the HTTP server
	<-dataReady

	// Start the HTTP server to serve the launch data
	serve(settings.Port, settings.Refresh, settings.LogRequests)
}

func updateLaunchesPeriodically(refreshInterval time.Duration, dataReady chan struct{}) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	var once sync.Once

	for {
		log.Println("Fetching launches...")
		err := spaceflightnow.UpdateLaunches()
		if err != nil {
			log.Printf("Failed to fetch launches: %v. Keeping previous data.", err)
		} else {
			log.Println("Launches updated successfully.")
			once.Do(func() {
				close(dataReady)
			})
		}

		<-ticker.C
	}
}
