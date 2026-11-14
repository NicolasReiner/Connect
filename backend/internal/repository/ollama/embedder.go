// Package ollama adapts a locally running Ollama server to the matcher's
// Embedder interface. Request texts and profiles never leave the host or
// private network: config validation rejects public endpoints.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HTTPDoer is the subset of *http.Client the embedder needs.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Embedder calls Ollama's /api/embed endpoint.
type Embedder struct {
	client    HTTPDoer
	baseURL   string
	model     string
	keepAlive string
}

// NewEmbedder creates an embedder for model served at baseURL. keepAlive
// (an Ollama duration such as "60m") keeps the model loaded between
// requests; loading it from disk takes several seconds.
func NewEmbedder(client HTTPDoer, baseURL, model, keepAlive string) *Embedder {
	return &Embedder{client: client, baseURL: strings.TrimRight(baseURL, "/"), model: model, keepAlive: keepAlive}
}

type embedRequest struct {
	Model     string   `json:"model"`
	Input     []string `json:"input"`
	KeepAlive string   `json:"keep_alive,omitempty"`
}

type embedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

// maxErrorBody caps how much of an error response is read into the error.
const maxErrorBody = 512

// Embed returns one vector per text, in input order.
func (e *Embedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	payload, err := json.Marshal(embedRequest{Model: e.model, Input: texts, KeepAlive: e.keepAlive})
	if err != nil {
		return nil, fmt.Errorf("ollama: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/api/embed", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("ollama: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama: request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return nil, fmt.Errorf("ollama: status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var decoded embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("ollama: decode response: %w", err)
	}
	if len(decoded.Embeddings) != len(texts) {
		return nil, fmt.Errorf("ollama: got %d embeddings for %d texts", len(decoded.Embeddings), len(texts))
	}
	return decoded.Embeddings, nil
}
