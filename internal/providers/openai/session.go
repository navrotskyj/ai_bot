package openai

import (
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
)

type Session struct {
	fm               *flow.Manager
	log              *wlog.Logger
	id               string
	responseChan     chan any // Channel for asynchronous responses from tool calls.
	cli              *Client
	flowConnection   string
	params           Params
	SessionLog       model.SessionLog
	inputTranscript  providers.Transcript
	outputTranscript providers.Transcript
	partsText        string
	writeChan        chan any
	closeChan        chan error
	totalToken       int
	exit             bool
}

func (s *Session) Id() string {
	return s.id
}

func (s *Session) Log() *model.SessionLog {

	return &s.SessionLog
}
