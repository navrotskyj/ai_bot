package service

import (
	"context"
	"encoding/json"
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/hashicorp/golang-lru/v2/simplelru"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/utils"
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

func (v *VoiceService) PrepareGemini(_ context.Context, flowConnection string, profileId int64, gp model.GeminiParams,
	functions any) (string, error) {
	if err := gp.Valid(); err != nil {
		return "", status.Error(codes.InvalidArgument, err.Error())
	}

	cli, err := v.getGeminiClient(profileId)
	if err != nil {
		return "", err
	}

	id := model.NewId()
	g := &gemini{
		v:              v,
		cli:            cli,
		id:             id,
		functions:      nil,
		params:         gp,
		flowConnection: flowConnection,
		cbQueue:        utils.SliceQueue[*genai.FunctionResponse]{},
	}

	if g.params.Model == "" {
		g.params.Model = defaultGeminiModel
	}

	g.log = v.log.With(
		wlog.String("id", id),
		wlog.String("model", g.params.Model),
	)
	if f, ok := functions.([]byte); ok {
		err = json.Unmarshal(f, &g.functions)
		if err != nil {
			g.log.Error(err.Error(), wlog.Err(err))
		}
	}
	v.request.Add(id, g)
	return id, nil
}

func (v *VoiceService) CallVoiceStream(stream ai_bots.VoiceBot_ConverseServer) error {
	r, err := stream.Recv()
	if err != nil {
		return err
	}
	switch m := r.Data.(type) {
	case *ai_bots.AudioRequest_Metadata:
		g, _ := v.request.Get(m.Metadata.InitialAiMessage) // todo
		if g == nil {
			return status.Error(codes.NotFound, "audio metadata not found")
		}

		switch in := g.(type) {
		case *gemini:
			defer func() {
				v.request.Remove(in.id)
			}()
			return GeminiVoice(v, stream, in)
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

func schedule(what func(), delay time.Duration) chan struct{} {
	stop := make(chan struct{})

	go func() {
		select {
		case <-time.After(delay):
			what()
		case <-stop:
			return
		}
	}()

	return stop
}
