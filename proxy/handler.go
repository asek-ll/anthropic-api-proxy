package proxy

import (
	"io"
	"log"
	"net/http"
	"time"
)

type Handler struct {
	config *Config
	client *http.Client
}

func NewHandler(config *Config) *Handler {
	return &Handler{
		config: config,
		client: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	targetURL := h.config.BaseURL + r.URL.Path
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	proxyReq, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	for name, values := range r.Header {
		if name == "Host" {
			continue
		}
		for _, value := range values {
			proxyReq.Header.Add(name, value)
		}
	}

	proxyReq.Header.Set("x-api-key", h.config.APIKey)

	resp, err := h.client.Do(proxyReq)
	if err != nil {
		log.Printf("Error forwarding request: %v", err)
		http.Error(w, "Bad gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if isStreamingRequest(r) || resp.Header.Get("Content-Type") == "text/event-stream" {
		err = handleStreamingResponse(w, resp)
		if err != nil {
			log.Printf("Error handling streaming response: %v", err)
		}
		duration := time.Since(start)
		log.Printf("%s %s %d %v (streaming)", r.Method, r.URL.Path, resp.StatusCode, duration)
		return
	}

	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)

	_, err = io.Copy(w, resp.Body)
	if err != nil {
		log.Printf("Error copying response: %v", err)
	}

	duration := time.Since(start)
	log.Printf("%s %s %d %v", r.Method, r.URL.Path, resp.StatusCode, duration)
}
