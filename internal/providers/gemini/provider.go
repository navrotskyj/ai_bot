package gemini

import (
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/wlog"
)

type Provider struct {
	fm  *flow.Manager
	log *wlog.Logger
}

func New(fm *flow.Manager, log *wlog.Logger) *Provider {
	return &Provider{
		fm:  fm,
		log: log,
	}
}

func (p *Provider) Name() string {
	return Name
}
