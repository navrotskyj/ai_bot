package openai

import (
	"context"
	"encoding/base64"
	"fmt"
	openairt "github.com/WqyJh/go-openai-realtime"
	"github.com/sashabaranov/go-openai"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/internal/providers"
	"go.uber.org/zap/buffer"
	"io"
	"log"
)

func (s *Session) Converse(debugWriter io.Writer, stream providers.ConverseStream) error {
	ctx, cancel := context.WithCancel(stream.Context())
	defer cancel()

	conn, err := s.cli.Connect(ctx, openairt.WithModel(s.params.Model))
	if err != nil {
		s.log.Error(err.Error())
		return err
	}

	s.SessionLog.Start()
	defer func() {
		cancel()

		if err != nil && err.Error() == "rpc error: code = Canceled desc = context canceled" {
			err = nil
		}
		s.SessionLog.Usage = map[string]any{
			"totalTokens": s.totalToken,
		}
		s.SessionLog.Stop(err)
	}()

	defer conn.Close()

	// Full response
	responseHandler := func(ctx context.Context, event openairt.ServerEvent) {
		if event.ServerEventType() == openairt.ServerEventTypeResponseAudioTranscriptDelta {
			return
		}
		if event.ServerEventType() == openairt.ServerEventTypeResponseAudioDelta {
			fmt.Println("responseHandler ", event.ServerEventType(), "<audio>")
		} else {
			fmt.Println("responseHandler ", event.ServerEventType(), event)
		}

		switch event.ServerEventType() {
		case openairt.ServerEventTypeResponseContentPartDone:
			msg := event.(openairt.ResponseContentPartDoneEvent)
			s.outputTranscript.Live(msg.Part.Transcript)
			s.SessionLog.Transcripts.Push(s.outputTranscript.Reset())

		case openairt.ServerEventTypeResponseAudioDelta:
			msg := event.(openairt.ResponseAudioDeltaEvent)
			data, err := base64.StdEncoding.DecodeString(msg.Delta)
			if err != nil {
				log.Fatal(err)
			}

			stream.Send(&ai_bots.ConverseResponse{
				AudioData: data,
			})

		case openairt.ServerEventTypeInputAudioBufferSpeechStarted:
			stream.Send(&ai_bots.ConverseResponse{
				StopTalk: true,
			})
			s.log.Debug("stop talk")
		case openairt.ServerEventTypeConversationItemInputAudioTranscriptionCompleted:
			text := event.(openairt.ConversationItemInputAudioTranscriptionCompletedEvent).Transcript
			s.inputTranscript.Live(text)
			s.SessionLog.Transcripts.Push(s.inputTranscript.Reset())

		case openairt.ServerEventTypeRateLimitsUpdated:
			msg := event.(openairt.RateLimitsUpdatedEvent)
			for _, v := range msg.RateLimits {
				fmt.Println(v)
			}

		case openairt.ServerEventTypeResponseDone:
			msg := event.(openairt.ResponseDoneEvent)
			if msg.Response.Usage != nil {
				s.totalToken = msg.Response.Usage.TotalTokens
				s.log.Debug(fmt.Sprintf("total tokens: %d", s.totalToken))
			}
		}
	}

	// Log handler
	logHandler := func(ctx context.Context, event openairt.ServerEvent) {
		switch event.ServerEventType() {
		case openairt.ServerEventTypeResponseAudioTranscriptDelta:
			return
		case openairt.ServerEventTypeError:
			s.log.Error(event.(openairt.ErrorEvent).Error.Message)
		default:
			fmt.Printf("[receive] %s\n", event.ServerEventType())
		}
	}

	connHandler := openairt.NewConnHandler(ctx, conn, responseHandler, logHandler)
	connHandler.Start()

	t := true
	f := false

	cs := openairt.ClientSession{
		Modalities:        nil,
		Instructions:      s.params.Instructions,
		Voice:             openairt.VoiceShimmer,
		InputAudioFormat:  openairt.AudioFormatPcm16,
		OutputAudioFormat: openairt.AudioFormatPcm16,
		InputAudioTranscription: &openairt.InputAudioTranscription{
			Model:    openai.Whisper1,
			Language: "uk",
		},
		TurnDetection: &openairt.ClientTurnDetection{
			Type: openairt.ClientTurnDetectionTypeServerVad,
			TurnDetectionParams: openairt.TurnDetectionParams{
				Threshold:         0.5,
				PrefixPaddingMs:   300,
				SilenceDurationMs: 500,
				CreateResponse:    &t,
				InterruptResponse: &f,
			},
		},
		Tools:                    nil,
		ToolChoice:               openairt.ToolChoiceAuto,
		Temperature:              &s.params.Temperature,
		MaxOutputTokens:          0,
		InputAudioNoiseReduction: nil,
	}

	if s.params.TextBot {
		cs.Modalities = []openairt.Modality{openairt.ModalityText}
	} else {
		cs.Modalities = []openairt.Modality{openairt.ModalityAudio, openairt.ModalityText}
	}

	err = conn.SendMessage(ctx, openairt.SessionUpdateEvent{
		Session: cs,
	})
	if err != nil {
		log.Fatal(err)
	}

	if s.params.StartMessage != "" {
		err = conn.SendMessage(ctx, openairt.ConversationItemCreateEvent{
			Item: openairt.MessageItem{
				Role: openairt.MessageRoleUser,
				Type: openairt.MessageItemTypeMessage,
				Content: []openairt.MessageContentPart{
					{
						Type: openairt.MessageContentTypeInputText,
						Text: s.params.StartMessage,
					},
				},
			},
		})
		if err != nil {
			return err
		}
	}

	var buf buffer.Buffer
	var message *ai_bots.ConverseRequest

	for {
		message, err = stream.Recv()
		if err != nil {
			return err
		}

		switch data := message.RequestType.(type) {
		case *ai_bots.ConverseRequest_Input:
			switch input := data.Input.Data.(type) {
			case *ai_bots.Input_AudioData:
				_, e := buf.Write(input.AudioData)
				if e != nil {
					panic(e.Error())
				}
				if buf.Len() < 1024*100 {
					continue
				}

				base64Audio := base64.StdEncoding.EncodeToString(buf.Bytes())
				buf.Reset()

				conn.SendMessage(ctx, openairt.InputAudioBufferAppendEvent{
					Audio: base64Audio,
				})
				//fmt.Println("[audio] ", len(base64Audio))
				//conn.SendMessage(ctx, openairt.InputAudioBufferCommitEvent{})
				//conn.SendMessage(ctx, openairt.ResponseCreateEvent{
				//	Response: openairt.ResponseCreateParams{
				//		Modalities: []openairt.Modality{openairt.ModalityText, openairt.ModalityAudio},
				//	},
				//})
			}

		}
	}
}
