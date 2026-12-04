package coursemapper

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Stage 5.3: Optional opt-in embedding reranker (R6.1 to R6.3).
//
// Embeddings NEVER run unless explicitly enabled via MATHUA_EMBED_BASE_URL
// (for example http://127.0.0.1:11434 for local Ollama with nomic-embed-text).
// Production on a 1 GB VM leaves this unset so zero background probes occur.
// Embeddings only reorder candidates that already passed the lexical gate:
// final = 0.7 * lexical + 0.3 * cosine.

type embeddingReranker struct {
	baseURL string
	model   string
	apiKey  string
	client  *http.Client

	mu    sync.RWMutex
	cache map[string][]float64
}

func newEmbeddingRerankerFromEnv() *embeddingReranker {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("MATHUA_EMBED_BASE_URL")), "/")
	if baseURL == "" {
		return nil
	}
	model := strings.TrimSpace(os.Getenv("MATHUA_EMBED_MODEL"))
	if model == "" {
		model = "nomic-embed-text"
	}
	return &embeddingReranker{
		baseURL: baseURL,
		model:   model,
		apiKey:  strings.TrimSpace(os.Getenv("MATHUA_EMBED_API_KEY")),
		client:  &http.Client{Timeout: 3 * time.Second},
		cache:   map[string][]float64{},
	}
}

func (e *embeddingReranker) enabled() bool {
	return e != nil && e.baseURL != "" && e.model != ""
}

// rerank blends 0.7*lexical + 0.3*cosine over at most the top 10 candidates
// that already passed the lexical gate (R6.1, R6.2). Any network or model
// failure silently leaves the lexical scores unchanged.
func (e *embeddingReranker) rerank(topicText string, candidates []scoredCandidate) {
	if !e.enabled() || len(candidates) < 2 || strings.TrimSpace(topicText) == "" {
		return
	}
	limit := 10
	if len(candidates) < limit {
		limit = len(candidates)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	qVec, ok := e.embed(ctx, "", topicText)
	if !ok || len(qVec) == 0 {
		return
	}
	for i := 0; i < limit; i++ {
		c := candidates[i].idx.concept
		cVec, ok := e.embed(ctx, c.ID, c.Label)
		if !ok || len(cVec) != len(qVec) {
			continue
		}
		cos := cosineSimilarity(qVec, cVec)
		if cos < 0 {
			cos = 0
		}
		candidates[i].score = 0.7*candidates[i].score + 0.3*cos
	}
}

func (e *embeddingReranker) embed(ctx context.Context, cacheKey, text string) ([]float64, bool) {
	if cacheKey != "" {
		e.mu.RLock()
		if v, ok := e.cache[cacheKey]; ok {
			e.mu.RUnlock()
			return v, true
		}
		e.mu.RUnlock()
	}

	// Support OpenAI-compatible /v1/embeddings and Ollama /api/embeddings.
	endpoint := e.baseURL + "/v1/embeddings"
	payload := map[string]any{"model": e.model, "input": text}
	if strings.HasSuffix(e.baseURL, "/v1") {
		endpoint = e.baseURL + "/embeddings"
	} else if strings.Contains(e.baseURL, "11434") {
		endpoint = e.baseURL + "/api/embeddings"
		payload = map[string]any{"model": e.model, "prompt": text}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	if e.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.apiKey)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, false
	}

	var vec []float64
	var ollamaResp struct {
		Embedding []float64 `json:"embedding"`
	}
	if err := json.Unmarshal(raw, &ollamaResp); err == nil && len(ollamaResp.Embedding) > 0 {
		vec = ollamaResp.Embedding
	} else {
		var openaiResp struct {
			Data []struct {
				Embedding []float64 `json:"embedding"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &openaiResp); err == nil && len(openaiResp.Data) > 0 {
			vec = openaiResp.Data[0].Embedding
		}
	}
	if len(vec) == 0 {
		return nil, false
	}
	if cacheKey != "" {
		e.mu.Lock()
		e.cache[cacheKey] = vec
		e.mu.Unlock()
	}
	return vec, true
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
