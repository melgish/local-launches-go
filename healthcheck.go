package main

import (
	"fmt"
	"net/http"
	"os"
)

func healthCheckAndExit() {
	code := 0
	port := getPort()
	resp, err := http.Get(fmt.Sprintf("http://localhost:%s/health", port))
	// Error or unexpected response is bad
	if err != nil || resp.StatusCode != 204 {
		code = 1
	}
	fmt.Printf("Health check Port=%s Exit =%d\n", port, code)
	os.Exit(code)
}
