package gemini

import (
	"context"
	"google.golang.org/genai"
)

const embedModel = "text-embedding-004"

func (c *Client) EmbedContent(ctx context.Context, text []string) ([][]float32, error) {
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

	res, err := c.Client.Models.EmbedContent(ctx, embedModel, contents, &genai.EmbedContentConfig{
		HTTPOptions:          nil,
		TaskType:             "",
		Title:                "",
		OutputDimensionality: nil,
		MIMEType:             "",
		AutoTruncate:         false,
	})
	if err != nil {
		return nil, err
	}

	// TODO
	if len(res.Embeddings) != len(contents) {
		return nil, nil
	}

	for _, v := range res.Embeddings {
		vectors = append(vectors, v.Values)
	}

	return vectors, nil
}
