package openai

import (
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type Session struct {
	fm             *flow.Manager
	log            *wlog.Logger
	id             string
	responseChan   chan any // Channel for asynchronous responses from tool calls.
	cli            *Client
	flowConnection string
	params         Params
	SessionLog     model.SessionLog
	partsText      string
	writeChan      chan any
	closeChan      chan error
}

func (g *Session) Id() string {
	return "todo"
}

func (g *Session) Log() *model.SessionLog {
	return &g.SessionLog
}
