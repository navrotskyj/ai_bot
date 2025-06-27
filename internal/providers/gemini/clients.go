package gemini

import (
	"context"
	"github.com/webitel/ai_bots/internal/model"
	"google.golang.org/genai"
)

type Client struct {
	id       int
	provider model.ProviderCredentials
	*genai.Client
}

func NewClient(ctx context.Context, provider model.ProviderCredentials) (*Client, error) {
	var gm *genai.Client

	conf, err := ClientConfigFromJson(provider.Credentials)
	if err != nil {
		return nil, err
	}

	gm, err = genai.NewClient(ctx, conf)
	if err != nil {
		return nil, err
	}

	cli := &Client{
		provider: provider,
		Client:   gm,
	}

	return cli, nil
}

func (c *Client) Id() int {
	return c.provider.Id
}
