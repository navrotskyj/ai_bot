package service

import (
	"context"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/hashicorp/golang-lru/v2/simplelru"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/ai_bots/internal/providers/openai"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"os"
	"time"
)

const (
	cacheSize = 1000
	cacheTime = time.Minute
)

type ProviderCredentialsStore interface {
	Get(ctx context.Context, id int, domainId int) (*model.ProviderCredentials, error)
}

type VoiceService struct {
	ctx              context.Context
	log              *wlog.Logger
	flow             *flow.Manager
	debugDir         string
	request          *expirable.LRU[string, any]
	geminiClients    *simplelru.LRU[int64, *genai.Client]
	credentialsStore ProviderCredentialsStore
}

func NewVoice(ctx context.Context, log *wlog.Logger, f *flow.Manager, c ProviderCredentialsStore) *VoiceService {
	geminiClients, err := simplelru.NewLRU[int64, *genai.Client](cacheSize, nil)
	if err != nil {
		panic(err.Error()) // cacheSize == 0
	}

	return &VoiceService{
		ctx:              ctx,
		credentialsStore: c,
		log:              log,
		flow:             f,
		debugDir:         os.Getenv("DEBUG_VOICE_DIR"),
		request:          expirable.NewLRU[string, any](cacheSize, nil, cacheTime),
		geminiClients:    geminiClients,
	}
}

func (v *VoiceService) PrepareGemini(_ context.Context, flowConnection string, profileId int64, gp gemini.VoiceParams) (string, error) {
	if err := gp.Valid(); err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}

	cli, err := v.getGeminiClient(profileId)
	if err != nil {
		return "", err
	}

	g := gemini.NewVoiceSession(cli, v.log, flowConnection, gp)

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

func (v *VoiceService) getGeminiClient(profileId int64) (*genai.Client, error) {
	cli, _ := v.geminiClients.Get(profileId)
	if cli != nil {
		return cli, nil
	}
	// TODO group + db
	var err error
	cli, err = genai.NewClient(v.ctx, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	if err != nil {
		return nil, err
	}

	v.geminiClients.Add(profileId, cli)
	return cli, nil
}
