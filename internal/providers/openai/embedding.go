package openai

import (
	"context"
	"errors"
)

// EmbedContent generates vector embeddings for a batch of texts.
// It's optimized for creating document embeddings for later retrieval (e.g., semantic search).
func (c *Client) EmbedContent(ctx context.Context, typeName string, text []string) ([][]float32, error) {
	return nil, errors.New("not implemented")
}
