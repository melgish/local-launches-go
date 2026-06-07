package main

import (
	"os"

	"local-launches/internal/health"
)

func main() {
	// Check for health-check command
	if len(os.Args) > 1 && os.Args[1] == "check" {
		health.CheckAndExit(getPort())
	}

	settings := loadSettings()

	dataReady := make(chan struct{})

	go updateLaunchesPeriodically(settings.RefreshInterval, dataReady)

	// Wait here for the first fetch to complete before starting the HTTP server
	<-dataReady

	// Start the HTTP server to serve the launch data
	serve(settings.HttpPort, settings.RefreshInterval, settings.LogRequests)
}
