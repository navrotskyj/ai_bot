package gemini

import (
	"context"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/ai_bots/internal/utils"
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
	var gm *genai.Client

	conf, err := ClientConfigFromJson(config.Credentials)
	if err != nil {
		return nil, err
	}

	gm, err = genai.NewClient(ctx, conf)
	if err != nil {
		return nil, err
	}

	cli := &Client{
		provider: p,
		Client:   gm,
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

func (c *Client) NewVoiceSession(flowConnection string, pr any) providers.VoiceSession {
	params := pr.(VoiceParams)
	p := c.provider

	if params.Model == "" {
		params.Model = defaultGeminiModel
	}
	id := model.NewId()
	g := &VoiceSession{
		fm:             p.fm,
		log:            p.log.With(wlog.String("id", id), wlog.String("model", params.Model)),
		id:             id,
		cbQueue:        utils.SliceQueue[*genai.FunctionResponse]{},
		cli:            c,
		flowConnection: flowConnection,
		params:         params,
		SessionLog: model.SessionLog{
			CreatedAt:     time.Now(),
			StartAt:       nil,
			StopAt:        nil,
			CallId:        "",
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
