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
	// cacheSize - the maximum number of voice sessions to keep in the LRU cache.
	cacheSize = 1000
	// cacheTime - the duration for which a voice session remains in the cache before expiring.
	cacheTime = time.Minute * 20
)

// ConverseService manages the lifecycle of voice bot sessions.
// It handles session preparation, streaming, and logging.
type ConverseService struct {
	ctx      context.Context
	log      *wlog.Logger
	flow     *flow.Manager
	debugDir string
	// voiceSession caches active voice sessions using an expirable LRU cache
	// to efficiently manage memory and session lifecycle.
	session *expirable.LRU[string, providers.Session]
	cs      *ClientService
	sl      *SessionLogService
}

// NewConverse creates a new instance of VoiceService.
func NewConverse(ctx context.Context, log *wlog.Logger, f *flow.Manager, cs *ClientService, sl *SessionLogService) *ConverseService {
	return &ConverseService{
		cs:       cs,
		sl:       sl,
		ctx:      ctx,
		log:      log,
		flow:     f,
		debugDir: os.Getenv("DEBUG_VOICE_DIR"),
		session:  expirable.NewLRU[string, providers.Session](cacheSize, nil, cacheTime),
	}
}

// Prepare initializes a new voice session for a given call.
// It retrieves the appropriate AI provider client, creates a new voice session,
// and stores it in the cache.
func (v *ConverseService) Prepare(ctx context.Context, callId, flowConnection string, profileId, domainId int, params any) (string, error) {

	cli, err := v.cs.Get(ctx, profileId, domainId)
	if err != nil {
		return "", err
	}

	// TODO: This check should be generalized to support multiple providers.
	if cli.Name() != gemini.Name {
		return "", status.Error(codes.InvalidArgument, "client is not gemini")
	}

	g := cli.NewSession(callId, flowConnection, params)

	v.session.Add(g.Id(), g)

	return g.Id(), nil
}

// DebugDir returns the directory path for storing debug files.
func (v *ConverseService) DebugDir() string {
	return v.debugDir
}

// ConverseStream handles the bidirectional gRPC stream for a voice conversation.
// It receives an initial metadata message to look up the session,
// then delegates the audio streaming to the session's Voice method.
func (v *ConverseService) ConverseStream(stream ai_bots.ConverseService_ConverseServer) error {
	r, err := stream.Recv()
	if err != nil {
		return err
	}

	switch m := r.RequestType.(type) {
	case *ai_bots.ConverseRequest_Config:
		// Retrieve the session from the cache using the ID from the metadata.
		conv, _ := v.session.Get(m.Config.DialogId)
		if conv == nil {
			return status.Error(codes.NotFound, "audio metadata not found")
		}

		// Ensure the session is removed from the cache and logged upon completion.
		defer func() {
			v.session.Remove(m.Config.DialogId)
			v.logSession(conv)
		}()

		var outDebug io.WriteCloser
		if v.DebugDir() != "" {
			// Create a debug file to dump the raw audio if a debug directory is configured.
			outDebug, err = os.OpenFile(v.DebugDir()+conv.Id()+".raw", os.O_WRONLY|os.O_CREATE, 0644)
			if err != nil {
				return err
			}
			defer outDebug.Close()
		}

		// Delegate the core voice processing to the session object.
		return conv.Converse(outDebug, stream)

	default:
		return status.Errorf(codes.Internal, "unexpected type %T", m)
	}
}

// logSession saves the session log to the database.
func (v *ConverseService) logSession(s providers.Session) {
	log := s.Log()
	if log != nil {
		err := v.sl.Create(v.ctx, log)
		if err != nil {
			v.log.Error("unable to create session log", wlog.Err(err))
		}
	}
}
