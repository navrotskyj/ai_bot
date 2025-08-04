package handler

import (
	"context"
	"fmt"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/grpc"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/ai_bots/internal/providers/openai"
	"github.com/webitel/wlog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type ConverseService interface {
	Prepare(ctx context.Context, callId, flowConnection string, profileId, domainId int, params any) (string, error)
	ConverseStream(stream ai_bots.ConverseService_ConverseServer) error
}

type Converse struct {
	ai_bots.UnsafeBotsServiceServer
	ai_bots.UnsafeConverseServiceServer
	svc        ConverseService
	connection string
	log        *wlog.Logger
}

func NewConverse(svc ConverseService, s *grpc.Server, l *wlog.Logger) *Converse {
	v := &Converse{
		svc:        svc,
		log:        l.With(wlog.String("handler", "voice")),
		connection: fmt.Sprintf("%s:%d", s.Host(), s.Port()),
	}
	ai_bots.RegisterBotsServiceServer(s, v)
	ai_bots.RegisterConverseServiceServer(s, v)

	return v
}

func (api *Converse) Gemini(ctx context.Context, in *ai_bots.GeminiRequest) (*ai_bots.GeminiResponse, error) {
	switch r := in.Input.(type) {
	case *ai_bots.GeminiRequest_Initial_:
		i := r.Initial
		gp := gemini.Params{
			TextBot: i.TextBot,
			Channel: i.Channel,
			SystemcInstruction: gemini.SystemcInstruction{
				Parts: nil,
				Role:  i.GetSystemInstruction().GetRole(),
			},
			VoiceName:       i.VoiceName,
			MediaResolution: i.MediaResolution,
			Temperature:     i.Temperature,
			Language:        i.Language,
			//TranscribeModel:   i.TranscribeModel,
			//TranscribeClient:  i.TranscribeClient,
			TranscribeVar:     i.TranscribeVar,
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

		if i.Vad != nil {
			gp.VAD = &gemini.VAD{
				StartOfSpeechSensitivity: i.Vad.StartOfSpeechSensitivity,
				EndOfSpeechSensitivity:   i.Vad.EndOfSpeechSensitivity,
			}
			if i.Vad.PrefixPaddingMs > 0 {
				gp.VAD.PrefixPaddingMs = &i.Vad.PrefixPaddingMs
			}
			if i.Vad.SilenceDurationMs > 0 {
				gp.VAD.SilenceDurationMs = &i.Vad.SilenceDurationMs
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
		return &ai_bots.GeminiResponse{
			Output: &ai_bots.GeminiResponse_Connected{
				Connected: &ai_bots.GeminiResponse_InitialResult{
					Connection: api.connection,
					DialogId:   id,
				},
			},
		}, nil
	default:
		return nil, errors.Errorf("invalid input")
	}
}

func (api *Converse) OpenAI(ctx context.Context, in *ai_bots.OpenAIRequest) (*ai_bots.OpenAIResponse, error) {
	switch r := in.Input.(type) {
	case *ai_bots.OpenAIRequest_Initial_:
		i := r.Initial
		gp := openai.Params{
			Channel:                 i.Channel,
			TextBot:                 i.TextBot,
			CallId:                  i.CallId,
			Model:                   i.Model,
			Events:                  nil,
			StartMessage:            i.StartMessage,
			Instructions:            i.Instructions,
			Voice:                   i.Voice,
			InputAudioTranscription: i.InputAudioTranscription,
			Functions:               i.Functions,
			TurnDetection:           i.TurnDetection,
			ToolChoice:              i.ToolChoice,
			//TranscribeClient:         i.TranscribeClient,
			//TranscribeModel:          i.TranscribeModel,
			TranscribeVar:            i.TranscribeVar,
			Temperature:              i.Temperature,
			MaxResponseOutputTokens:  i.MaxResponseOutputTokens,
			InputAudioNoiseReduction: i.InputAudioNoiseReduction,
			Language:                 i.Language,
		}

		if len(i.Events) != 0 {
			gp.Events = make([]openai.Event, 0, len(i.Events))
			for _, event := range i.Events {
				gp.Events = append(gp.Events, openai.Event{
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
		return &ai_bots.OpenAIResponse{
			Output: &ai_bots.OpenAIResponse_Connected{
				Connected: &ai_bots.OpenAIResponse_InitialResult{
					Connection: api.connection,
					DialogId:   id,
				},
			},
		}, nil
	default:
		return nil, errors.Errorf("invalid input")
	}
}

func (api *Converse) STT(ctx context.Context, in *ai_bots.STTRequest) (*ai_bots.STTResponse, error) {
	//TODO implement me
	panic("implement me")
}

func (api *Converse) Converse(stream ai_bots.ConverseService_ConverseServer) error {
	return api.svc.ConverseStream(stream)
}
