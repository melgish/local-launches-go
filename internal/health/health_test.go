package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegister(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("GET /health status = %d; want %d", w.Code, http.StatusNoContent)
	}
}

func TestCheckAndExitWithBaseURLAndClient(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	exitCode := -1
	exit := func(code int) { exitCode = code }

	CheckAndExitWithBaseURLAndClient(srv.URL, &http.Client{}, exit)

	if exitCode != 0 {
		t.Errorf("exit code = %d; want 0", exitCode)
	}
}
