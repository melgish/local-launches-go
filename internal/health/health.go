package health

import (
	"log"
	"net"
	"net/http"
	"os"
)

// Route to expose for docker health check
const route = "/health"

// Set up http handler for docker health check.
func Register(mux *http.ServeMux) {
	mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		// 204 is enough to know it worked
		w.WriteHeader(http.StatusNoContent)
	})
}

// Make local http request to check health.
func CheckAndExit(port string) {
	resp, err := http.Get("http://" + net.JoinHostPort("localhost", port) + route)
	if (err == nil) {
		// There shouldn't be a body.
		defer resp.Body.Close()
	}
	code := 0
	// Error response, or unexpected status code are both bad news.
	if err != nil || resp.StatusCode != http.StatusNoContent {
		code = 1
	}

	log.Printf("Health result %d", code)
	os.Exit(code)
}
