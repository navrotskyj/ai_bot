package gemini

import (
	"context"
	"errors"
	"fmt"
	"google.golang.org/genai"
)

const embedModel = "text-embedding-004"

// EmbedContent generates vector embeddings for a batch of texts.
// It's optimized for creating document embeddings for later retrieval (e.g., semantic search).
func (c *Client) EmbedContent(ctx context.Context, typeName string, text []string) ([][]float32, error) {
	if len(text) == 0 {
		return nil, errors.New("embed content requires at least one text")
	}

	vectors := make([][]float32, 0, len(text))
	contents := make([]*genai.Content, 0, len(text))
	for _, t := range text {
		contents = append(contents, &genai.Content{
			Parts: []*genai.Part{
				{
					Text: t,
				},
			},
		})
	}

	/*
	 * `RETRIEVAL_DOCUMENT`: для текстів, які будуть зберігатися в базі даних для пошуку.
	 * `RETRIEVAL_QUERY`: для пошукового запиту, який буде порівнюватися з документами в базі.
	 * `SEMANTIC_SIMILARITY`: для порівняння схожості двох текстів.
	 * `CLASSIFICATION`: для завдань класифікації.
	 */

	if typeName == "" {
		typeName = "RETRIEVAL_DOCUMENT"
	}

	// Make the API call to get embeddings.
	res, err := c.Client.Models.EmbedContent(ctx, embedModel, contents, &genai.EmbedContentConfig{
		// Specify the task type for better embedding quality.
		TaskType: typeName,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to embed content: %w", err)
	}

	// Sanity check: ensure the number of embeddings matches the number of input texts.
	if len(res.Embeddings) != len(contents) {
		return nil, fmt.Errorf("gemini: mismatched number of embeddings returned (got %d, want %d)", len(res.Embeddings), len(contents))
	}

	// Extract the float vectors from the response.
	for _, v := range res.Embeddings {
		vectors = append(vectors, v.Values)
	}

	return vectors, nil
}
