package config

import (
	"os"
	"testing"
	"time"
)

func getEnv(key string) string {
	val, _ := os.LookupEnv(key)
	return val
}

func setEnv(key, val string) {
	os.Setenv(key, val)
}

func unsetEnv(key string) {
	os.Unsetenv(key)
}

func cleanup() {
	unsetEnv(EnvPort)
	unsetEnv(EnvLogRequests)
	unsetEnv(EnvRefresh)
	Reset()
}

func TestGetPort_Default(t *testing.T) {
	cleanup()
	got := GetPort()
	if got != DefaultPort {
		t.Errorf("GetPort() = %q, want %q", got, DefaultPort)
	}
}

func TestGetPort_Custom(t *testing.T) {
	cleanup()
	setEnv(EnvPort, "9090")
	defer cleanup()

	got := GetPort()
	if got != "9090" {
		t.Errorf("GetPort() = %q, want %q", got, "9090")
	}
}

func TestGet_NoSettings(t *testing.T) {
	cleanup()
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Port != DefaultPort {
		t.Errorf("Port = %q, want %q", got.Port, DefaultPort)
	}
	if got.LogRequests != DefaultLogRequests {
		t.Errorf("LogRequests = %v, want %v", got.LogRequests, DefaultLogRequests)
	}
	if got.Refresh != DefaultRefresh {
		t.Errorf("Refresh = %v, want %v", got.Refresh, DefaultRefresh)
	}
}

func TestGet_CustomPort(t *testing.T) {
	cleanup()
	setEnv(EnvPort, "4444")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Port != "4444" {
		t.Errorf("Port = %q, want %q", got.Port, "4444")
	}
}

func TestGet_CustomRefresh(t *testing.T) {
	cleanup()
	setEnv(EnvRefresh, "30m")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Refresh != 30*time.Minute {
		t.Errorf("Refresh = %v, want 30m", got.Refresh)
	}
}

func TestGet_CustomLogRequests(t *testing.T) {
	cleanup()
	setEnv(EnvLogRequests, "true")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !got.LogRequests {
		t.Errorf("LogRequests = %v, want true", got.LogRequests)
	}
}

func TestGet_InvalidRefresh(t *testing.T) {
	cleanup()
	setEnv(EnvRefresh, "not-a-duration")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for invalid REFRESH")
	}
}

func TestGet_ZeroRefresh(t *testing.T) {
	cleanup()
	setEnv(EnvRefresh, "0s")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for zero REFRESH")
	}
}

func TestGet_NegativeRefresh(t *testing.T) {
	cleanup()
	setEnv(EnvRefresh, "-1h")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for negative REFRESH")
	}
}

func TestMustGet(t *testing.T) {
	cleanup()
	defer cleanup()

	got := MustGet()
	if got == nil {
		t.Fatal("MustGet() returned nil")
	}
}

func TestSingleton(t *testing.T) {
	cleanup()
	setEnv(EnvPort, "7777")
	defer cleanup()

	got1, _ := Get()
	got2, _ := Get()
	if got1.Port != got2.Port {
		t.Error("Get() did not return singleton instance")
	}
	if got1 != got2 {
		t.Error("Get() returned different instances on subsequent calls")
	}
}
