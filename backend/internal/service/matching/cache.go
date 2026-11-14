package matching

import (
	"context"
	"errors"
	"sync"
)

var errVectorCount = errors.New("matching: embedder returned a different number of vectors than texts")

// CachedEmbedder memoizes vectors per exact text. Profiles and skill names
// change rarely, so after the first request only the new request sentence
// has to go through the model. The cache is bounded: when full it is
// cleared wholesale, which is simpler than LRU and fine at community scale.
type CachedEmbedder struct {
	next       Embedder
	maxEntries int
	mu         sync.Mutex
	vectors    map[string][]float32
}

// NewCachedEmbedder wraps next with an in-memory cache of maxEntries texts.
func NewCachedEmbedder(next Embedder, maxEntries int) *CachedEmbedder {
	return &CachedEmbedder{next: next, maxEntries: maxEntries, vectors: make(map[string][]float32)}
}

// Embed returns cached vectors and embeds only the texts not seen before.
func (c *CachedEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	result := make([][]float32, len(texts))
	missing := c.fillFromCache(texts, result)
	if len(missing) == 0 {
		return result, nil
	}
	pending := make([]string, 0, len(missing))
	for text := range missing {
		pending = append(pending, text)
	}
	vectors, err := c.next.Embed(ctx, pending)
	if err != nil {
		return nil, err
	}
	if len(vectors) != len(pending) {
		return nil, errVectorCount
	}
	c.store(pending, vectors)
	for i, text := range pending {
		for _, slot := range missing[text] {
			result[slot] = vectors[i]
		}
	}
	return result, nil
}

// fillFromCache copies hits into result and returns, per missing text, the
// result slots that still need a vector.
func (c *CachedEmbedder) fillFromCache(texts []string, result [][]float32) map[string][]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	missing := make(map[string][]int)
	for i, text := range texts {
		if vector, ok := c.vectors[text]; ok {
			result[i] = vector
			continue
		}
		missing[text] = append(missing[text], i)
	}
	return missing
}

func (c *CachedEmbedder) store(texts []string, vectors [][]float32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.vectors)+len(texts) > c.maxEntries {
		c.vectors = make(map[string][]float32)
	}
	for i, text := range texts {
		c.vectors[text] = vectors[i]
	}
}
