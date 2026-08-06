// Command mockai is a local-only SSE provider used by browser and integration
// tests. It never contacts a real model or reads credentials.
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("MOCK_AI_PORT")
	if port == "" {
		port = "50123"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		drainRequest(r)
		streamHeaders(w)
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"这是本地模拟 AI 对页面数据的解释。\"},\"finish_reason\":null}]}\n\ndata: [DONE]\n\n")
	})
	mux.HandleFunc("/v1/responses", func(w http.ResponseWriter, r *http.Request) {
		drainRequest(r)
		streamHeaders(w)
		_, _ = io.WriteString(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"这是本地模拟 AI 对页面数据的解释。\"}\n\nevent: response.completed\ndata: {\"type\":\"response.completed\"}\n\n")
	})
	mux.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		drainRequest(r)
		streamHeaders(w)
		_, _ = io.WriteString(w, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"这是本地模拟 AI 对页面数据的解释。\"}}\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
	})
	address := "127.0.0.1:" + port
	log.Printf("local mock AI listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

func drainRequest(r *http.Request) {
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
	_ = r.Body.Close()
}

func streamHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Mock-AI", fmt.Sprint(true))
}
