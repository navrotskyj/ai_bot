package handler

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/grpc"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/wlog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type VoiceService interface {
	Prepare(ctx context.Context, callId, flowConnection string, profileId, domainId int, params any) (string, error)
	CallVoiceStream(stream ai_bots.VoiceBot_ConverseServer) error
}

type Voice struct {
	ai_bots.UnsafeBotsServiceServer
	ai_bots.UnsafeVoiceBotServer
	svc        VoiceService
	connection string
	log        *wlog.Logger
}

func NewVoice(svc VoiceService, s *grpc.Server, l *wlog.Logger) *Voice {
	v := &Voice{
		svc:        svc,
		log:        l.With(wlog.String("handler", "voice")),
		connection: fmt.Sprintf("%s:%d", s.Host(), s.Port()),
	}
	ai_bots.RegisterBotsServiceServer(s, v)
	ai_bots.RegisterVoiceBotServer(s, v)

	return v
}

func (api *Voice) VoiceGemini(ctx context.Context, in *ai_bots.VoiceGeminiRequest) (*ai_bots.VoiceGeminiResponse, error) {
	switch r := in.Input.(type) {
	case *ai_bots.VoiceGeminiRequest_Initial_:
		i := r.Initial
		gp := gemini.VoiceParams{
			SystemcInstruction: gemini.SystemcInstruction{
				Parts: nil,
				Role:  i.GetSystemInstruction().GetRole(),
			},
			VoiceName:         i.VoiceName,
			MediaResolution:   i.MediaResolution,
			Temperature:       i.Temperature,
			Language:          i.Language,
			TranscribeModel:   i.TranscribeModel,
			TranscribeClient:  i.TranscribeClient,
			Model:             i.Model,
			SessionResumption: nil,
			StartMessage:      i.StartMessage,
			Tools:             i.Functions,
		}

		gp.SystemcInstruction.Parts = make([]gemini.Part, 0, len(i.GetSystemInstruction().GetParts()))
		for _, part := range i.GetSystemInstruction().GetParts() {
			gp.SystemcInstruction.Parts = append(gp.SystemcInstruction.Parts, gemini.Part{
				Text: part.Text,
			})
		}

		if i.SessionResumption != nil {
			gp.SessionResumption = &gemini.SessionResumption{
				Handle:      i.SessionResumption.Handle,
				Transparent: i.SessionResumption.Transparent,
			}
		}

		if len(i.Events) != 0 {
			gp.Events = make([]gemini.Event, 0, len(i.Events))
			for _, event := range i.Events {
				gp.Events = append(gp.Events, gemini.Event{
					Timeout: time.Second * time.Duration(event.Sec),
					Name:    event.Name,
				})
			}
		}

		if err := gp.Valid(); err != nil {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		id, err := api.svc.Prepare(ctx, i.CallId, i.FlowConnection, int(i.ProfileId), int(i.DomainId), gp)
		if err != nil {
			api.log.Error(err.Error())
			return nil, err
		}
		return &ai_bots.VoiceGeminiResponse{
			Output: &ai_bots.VoiceGeminiResponse_Connected{
				Connected: &ai_bots.VoiceGeminiResponse_InitialResult{
					Connection: api.connection,
					DialogId:   id,
				},
			},
		}, nil
	default:
		return nil, errors.Errorf("invalid input")
	}
}

func (api *Voice) STT(ctx context.Context, in *ai_bots.STTRequest) (*ai_bots.STTResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (api *Voice) Converse(stream ai_bots.VoiceBot_ConverseServer) error {
	return api.svc.CallVoiceStream(stream)
}
