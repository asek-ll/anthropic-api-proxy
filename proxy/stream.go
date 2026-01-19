package proxy

import (
	"bufio"
	"io"
	"net/http"
)

func isStreamingRequest(r *http.Request) bool {
	return r.Header.Get("Accept") == "text/event-stream"
}

func handleStreamingResponse(w http.ResponseWriter, resp *http.Response) error {
	flusher, ok := w.(http.Flusher)
	if !ok {
		_, err := io.Copy(io.Discard, resp.Body)
		return err
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(resp.StatusCode)
	flusher.Flush()

	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		_, writeErr := w.Write(line)
		if writeErr != nil {
			return writeErr
		}
		flusher.Flush()
	}
}
