package gemini

import (
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"sync/atomic"
)

type Session struct {
	fm               *flow.Manager
	log              *wlog.Logger
	id               string
	responseChan     chan any // Channel for asynchronous responses from tool calls.
	cli              *Client
	flowConnection   string
	params           Params
	speechConfig     *genai.SpeechConfig
	SessionLog       model.SessionLog
	inputTranscript  providers.Transcript // Accumulates user's speech.
	outputTranscript providers.Transcript // Accumulates model's speech.
	partsText        string
	writeChan        chan genai.LiveRealtimeInput
	closeChan        chan error
	totalToken       int
	exit             bool
	isBotSpeaking    atomic.Bool
}

func (g *Session) Id() string {
	return g.id
}

func (g *Session) Log() *model.SessionLog {
	return &g.SessionLog
}

func (g *Session) Close() {
	close(g.closeChan)
	close(g.responseChan)
	close(g.writeChan)
}

func (g *Session) SetStopping() {
	g.exit = true
}
