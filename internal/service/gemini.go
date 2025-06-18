package service

import (
	"context"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/utils"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"google.golang.org/protobuf/types/known/structpb"
	"os"
)

type gemini struct {
	v              *VoiceService
	log            *wlog.Logger
	id             string
	functions      []*genai.FunctionDeclaration
	cbQueue        utils.SliceQueue[*genai.FunctionResponse]
	cli            *genai.Client
	flowConnection string
	params         model.GeminiParams
	outDebug       *os.File
}

func (g *gemini) execFn(flowCtx context.Context, session *genai.Session, f *genai.FunctionCall) {
	g.log.Debug("call function",
		wlog.String("function", f.Name),
		wlog.Any("args", f.Args),
	)
	r := &workflow.VoiceBotExecuteFunctionRequest{
		DialogId: g.id,
		Name:     f.Name,
		Args:     nil,
	}
	if f.Args != nil {
		r.Args, _ = structpb.NewStruct(f.Args)
	}

	res, err := g.v.flow.Api().VoiceBotExecuteFunction(flowCtx, r)
	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	scheduling := genai.FunctionResponseSchedulingInterrupt
	if res.Scheduling != "" {
		scheduling = genai.FunctionResponseScheduling(res.Scheduling)
	}

	g.cbQueue.Enqueue(&genai.FunctionResponse{
		WillContinue: &res.WillContinue,
		Scheduling:   scheduling,
		ID:           f.ID,
		Name:         f.Name,
		Response:     res.Response.AsMap(),
	})

	err = session.SendToolResponse(genai.LiveToolResponseInput{
		FunctionResponses: []*genai.FunctionResponse{
			{
				WillContinue: &res.WillContinue,
				Scheduling:   scheduling,
				ID:           f.ID,
				Name:         f.Name,
				Response:     res.Response.AsMap(),
			},
		},
	})

	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
	}
}
