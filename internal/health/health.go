package health

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

// Set up http handler for docker health check.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		// 204 is enough to know it worked.
		w.WriteHeader(http.StatusNoContent)
	})
}

// Make local http request to check health.
func CheckAndExit(port string) {
	addr := net.JoinHostPort("localhost", port)
	CheckAndExitWithBaseURLAndClient("http://"+addr, &http.Client{Timeout: 5 * time.Second}, os.Exit)
}

// CheckAndExitWithBaseURLAndClient is the internal implementation.
// Exposed for testing with injected client and exit function.
func CheckAndExitWithBaseURLAndClient(baseURL string, client *http.Client, exit func(int)) {
	resp, err := client.Get(baseURL + "/health")
	if err == nil {
		// There shouldn't be a body.
		defer resp.Body.Close()
	}
	code := 0
	// Error response, or unexpected status code are both bad news.
	if err != nil || resp.StatusCode != http.StatusNoContent {
		code = 1
	}

	log.Printf("Health result %d", code)
	exit(code)
}
