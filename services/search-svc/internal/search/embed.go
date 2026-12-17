package search

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"net/http"
	"strings"
	"unicode"
)

// embed turns texts into vectors through an OpenAI-compatible
// /v1/embeddings API: text-embeddings-inference self-hosted (ADR 0006) or a
// hosted provider, chosen by EMBEDDING_URL alone.
func (s *Server) embed(ctx context.Context, texts []string) ([][]float32, error) {
	var res struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := call(ctx, s.HTTP, s.Embed, http.MethodPost, "/v1/embeddings",
		map[string]any{"model": s.Model, "input": texts}, &res); err != nil {
		return nil, fmt.Errorf("embedding: %w", err)
	}
	if len(res.Data) != len(texts) {
		return nil, fmt.Errorf("embedding: got %d vectors for %d texts", len(res.Data), len(texts))
	}
	out := make([][]float32, len(texts))
	for i, d := range res.Data {
		if len(d.Embedding) != s.Dims {
			return nil, fmt.Errorf("embedding: model returned %d dimensions, EMBEDDING_DIMENSIONS is %d", len(d.Embedding), s.Dims)
		}
		out[i] = d.Embedding
	}
	return out, nil
}

// FakeEmbedder serves /v1/embeddings for local development where the real
// model can't be downloaded: words are hashed into dims buckets (a bag of
// words), so events sharing words still come out "similar". Never semantic,
// never for production (main refuses APP_ENV=production).
func FakeEmbedder(key string, dims int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/embeddings" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+key {
			http.Error(w, "bad key", http.StatusUnauthorized)
			return
		}
		var in struct {
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		type item struct {
			Embedding []float32 `json:"embedding"`
			Index     int       `json:"index"`
		}
		out := make([]item, len(in.Input))
		for i, t := range in.Input {
			out[i] = item{hashVector(t, dims), i}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": out})
	})
}

func hashVector(text string, dims int) []float32 {
	v := make([]float32, dims)
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		h := fnv.New32a()
		h.Write([]byte(word))
		n := h.Sum32()
		sign := float32(1)
		if n&1 == 1 {
			sign = -1
		}
		v[int(n>>1)%dims] += sign
	}
	var norm float64
	for _, x := range v {
		norm += float64(x * x)
	}
	if norm == 0 {
		v[0] = 1 // Qdrant rejects a zero vector under cosine
		return v
	}
	for i := range v {
		v[i] /= float32(math.Sqrt(norm))
	}
	return v
}
