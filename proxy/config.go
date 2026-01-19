package proxy

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	APIKey     string
	Port       int
	BaseURL    string
	LogLevel   string
}

func LoadConfig() (*Config, error) {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
	}

	port := 8080
	if portStr := os.Getenv("PROXY_PORT"); portStr != "" {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, fmt.Errorf("invalid PROXY_PORT: %w", err)
		}
		port = p
	}

	baseURL := os.Getenv("ANTHROPIC_API_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	return &Config{
		APIKey:   apiKey,
		Port:     port,
		BaseURL:  baseURL,
		LogLevel: logLevel,
	}, nil
}
