package service

import (
	"context"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/ai_bots/internal/providers/openai"
	"github.com/webitel/wlog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"time"
)

const (
	cacheSize = 1000
	cacheTime = time.Minute
)

type VoiceService struct {
	ctx      context.Context
	log      *wlog.Logger
	flow     *flow.Manager
	debugDir string
	request  *expirable.LRU[string, any]
	cs       *ClientService
}

func NewVoice(ctx context.Context, log *wlog.Logger, f *flow.Manager, cs *ClientService) *VoiceService {

	return &VoiceService{
		cs:       cs,
		ctx:      ctx,
		log:      log,
		flow:     f,
		debugDir: os.Getenv("DEBUG_VOICE_DIR"),
		request:  expirable.NewLRU[string, any](cacheSize, nil, cacheTime),
	}
}

func (v *VoiceService) PrepareGemini(ctx context.Context, flowConnection string, profileId, domainId int, gp gemini.VoiceParams) (string, error) {
	if err := gp.Valid(); err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}

	cli, err := v.cs.Get(ctx, profileId, domainId)
	if err != nil {
		return "", err
	}

	g := gemini.NewVoiceSession(cli.(*gemini.Client), v.log, flowConnection, gp)

	v.request.Add(g.Id(), g)
	return g.Id(), nil
}

func (v *VoiceService) DebugDir() string {
	return v.debugDir
}

func (v *VoiceService) CallVoiceStream(stream ai_bots.VoiceBot_ConverseServer) error {
	r, err := stream.Recv()
	if err != nil {
		return err
	}
	switch m := r.Data.(type) {
	case *ai_bots.AudioRequest_Metadata:
		voice, _ := v.request.Get(m.Metadata.InitialAiMessage) // todo
		if voice == nil {
			return status.Error(codes.NotFound, "audio request not found")
		}

		defer func() {
			v.request.Remove(m.Metadata.InitialAiMessage)
		}()

		switch session := voice.(type) {
		case *gemini.VoiceSession:
			return gemini.Voice(v, v.flow, stream, session)
		case *openai.VoiceSession:
			return openai.Voice(v, v.flow, stream, session)

		}

	default:
		return status.Errorf(codes.Internal, "unexpected type %T", m)
	}

	return status.Errorf(codes.Internal, "unexpected type %T", r)
}
