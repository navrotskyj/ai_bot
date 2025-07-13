package openai

import (
	"context"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"time"
)

type Client struct {
	config   model.ProviderCredentials
	provider *Provider
	*genai.Client
}

func (p *Provider) NewClient(ctx context.Context, config model.ProviderCredentials) (providers.Client, error) {

	cli := &Client{
		provider: p,
		config:   config,
	}
	cli.config.Credentials = nil

	return cli, nil
}

func (c *Client) Id() int {
	return c.config.Id
}

func (c *Client) Provider() providers.Provider {
	return c.provider
}

func (c *Client) Name() string {
	return c.provider.Name()
}

func (c *Client) NewSession(callId, flowConnection string, pr any) providers.Session {
	params := pr.(Params)
	p := c.provider

	id := model.NewId()
	log := p.log.With(wlog.String("id", id), wlog.String("model", params.Model))
	g := &Session{
		fm:             p.fm,
		log:            log,
		id:             id,
		responseChan:   make(chan any, 10),
		writeChan:      make(chan any, 100),
		closeChan:      make(chan error),
		cli:            c,
		flowConnection: flowConnection,
		params:         params,
		SessionLog: model.SessionLog{
			CreatedAt:     time.Now(),
			StartAt:       nil,
			StopAt:        nil,
			CallId:        callId,
			Channel:       params.Channel,
			Model:         params.Model,
			DialogId:      id,
			ProfileId:     c.Id(),
			Transcripts:   nil,
			Error:         nil,
			FunctionCalls: nil,
		},
	}

	return g
}
