package gemini

import (
	"context"
	"fmt"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
)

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

	res, err := c.Client.Models.EmbedContent(ctx, "text-embedding-004", contents, &genai.EmbedContentConfig{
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

func init1() {
	p := New(nil, wlog.GlobalLogger())
	ctx := context.Background()
	cli, err := p.NewClient(ctx, model.ProviderCredentials{
		Id:           0,
		Name:         "",
		DomainId:     0,
		Description:  nil,
		ProviderName: "",
		Credentials:  []byte(`{"APIKey":"AIzaSyC59gb6tlqr0EJXg4_hPTjgFGhGDHejFgA"}`),
	})
	if err != nil {
		panic(err)
	}

	c, _ := cli.(*Client)
	vec, err := c.EmbedContent(ctx, []string{
		"Hello",
		"привіт, мене звати ігор",
	})
	if err != nil {
		panic(err.Error())
	}
	fmt.Println(vec)
}
