package ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmbed(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		texts   []string
		want    [][]float32
		wantErr string
	}{
		{"success", http.StatusOK, `{"embeddings":[[1,2],[3,4]]}`, []string{"a", "b"}, [][]float32{{1, 2}, {3, 4}}, ""},
		{"model missing", http.StatusNotFound, `{"error":"model not found"}`, []string{"a"}, nil, "status 404: {\"error\":\"model not found\"}"},
		{"count mismatch", http.StatusOK, `{"embeddings":[[1]]}`, []string{"a", "b"}, nil, "got 1 embeddings for 2 texts"},
		{"bad json", http.StatusOK, `not json`, []string{"a"}, nil, "decode response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got embedRequest
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/embed", r.URL.Path)
				assert.Equal(t, http.MethodPost, r.Method)
				require.NoError(t, json.NewDecoder(r.Body).Decode(&got))
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			vectors, err := NewEmbedder(server.Client(), server.URL+"/", "test-model", "60m").Embed(context.Background(), tt.texts)

			assert.Equal(t, "test-model", got.Model)
			assert.Equal(t, tt.texts, got.Input)
			assert.Equal(t, "60m", got.KeepAlive)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, vectors)
		})
	}
}

func TestEmbedNoTextsSkipsRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("no request expected")
	}))
	defer server.Close()

	vectors, err := NewEmbedder(server.Client(), server.URL, "m", "").Embed(context.Background(), nil)

	require.NoError(t, err)
	assert.Nil(t, vectors)
}

func TestEmbedUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()

	_, err := NewEmbedder(http.DefaultClient, url, "m", "").Embed(context.Background(), []string{"a"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "ollama: request")
}
