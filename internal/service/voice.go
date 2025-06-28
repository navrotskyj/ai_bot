package service

import (
	"context"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/wlog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"os"
	"time"
)

const (
	cacheSize = 1000
	cacheTime = time.Minute
)

type VoiceService struct {
	ctx          context.Context
	log          *wlog.Logger
	flow         *flow.Manager
	debugDir     string
	voiceSession *expirable.LRU[string, providers.VoiceSession]
	cs           *ClientService
	sl           *SessionLogService
}

func NewVoice(ctx context.Context, log *wlog.Logger, f *flow.Manager, cs *ClientService, sl *SessionLogService) *VoiceService {
	return &VoiceService{
		cs:           cs,
		sl:           sl,
		ctx:          ctx,
		log:          log,
		flow:         f,
		debugDir:     os.Getenv("DEBUG_VOICE_DIR"),
		voiceSession: expirable.NewLRU[string, providers.VoiceSession](cacheSize, nil, cacheTime),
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

	// TODO
	if cli.Name() != gemini.Name {
		return "", status.Error(codes.InvalidArgument, "client is not gemini")
	}

	g := cli.NewVoiceSession(flowConnection, gp)

	v.voiceSession.Add(g.Id(), g)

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
		voice, _ := v.voiceSession.Get(m.Metadata.InitialAiMessage) // todo
		if voice == nil {
			return status.Error(codes.NotFound, "audio metadata not found")
		}

		defer func() {
			v.voiceSession.Remove(m.Metadata.InitialAiMessage)
			v.logSession(voice)
		}()

		var outDebug io.WriteCloser
		if v.DebugDir() != "" {
			outDebug, err = os.OpenFile(v.DebugDir()+voice.Id()+".raw", os.O_WRONLY|os.O_CREATE, 0644)
			if err != nil {
				return err
			}
			defer outDebug.Close()
		}

		return voice.Voice(outDebug, stream)

	default:
		return status.Errorf(codes.Internal, "unexpected type %T", m)
	}
}

func (v *VoiceService) logSession(s providers.VoiceSession) {
	log := s.Log()
	if log != nil {
		err := v.sl.Create(v.ctx, log)
		if err != nil {
			v.log.Error("unable to create session log", wlog.Err(err))
		}
	}
}
