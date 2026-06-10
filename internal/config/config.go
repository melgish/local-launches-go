package config

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

const (
	DefaultPort        = "8080"
	DefaultLogRequests = false
	DefaultRefresh     = 4 * time.Hour

	EnvPort        = "HTTP_PORT"
	EnvLogRequests = "LOG_REQUESTS"
	EnvRefresh     = "REFRESH"
)

type Settings struct {
	Port          string
	LogRequests   bool
	Refresh       time.Duration
}

var (
	instance *Settings
	once     sync.Once
	loadErr  error
)

// GetPort returns the HTTP port from environment or default.
func GetPort() string {
	str := os.Getenv(EnvPort)
	if str == "" {
		return DefaultPort
	}
	return str
}

// Load all configuration from the environment.
func loadFromEnv() (*Settings, error) {
	var missing []string

	s := &Settings{
		Port:        GetPort(),
		LogRequests: DefaultLogRequests,
		Refresh:     DefaultRefresh,
	}

	str := os.Getenv(EnvLogRequests)
	if str != "" {
		s.LogRequests = str == "true"
	}

	str = os.Getenv(EnvRefresh)
	if str != "" {
		duration, err := time.ParseDuration(str)
		if err != nil {
			missing = append(missing, "REFRESH could not be parsed as a duration.")
		} else if duration <= 0 {
			missing = append(missing, "REFRESH must be positive.")
		} else {
			s.Refresh = duration
		}
	}

	if len(missing) > 0 {
		for _, v := range missing {
			log.Printf("ENV: %s\n", v)
		}
		return nil, fmt.Errorf("The configuration is not valid.")
	}

	return s, nil
}

// Get the current settings.
func Get() (*Settings, error) {
	once.Do(func() {
		instance, loadErr = loadFromEnv()
	})
	return instance, loadErr
}

// MustGet the current settings or exit.
func MustGet() *Settings {
	s, err := Get()
	if err != nil {
		log.Fatalln(err)
	}
	return s
}

// Reset clears the singleton state for testing.
func Reset() {
	once = sync.Once{}
	instance = nil
	loadErr = nil
}
