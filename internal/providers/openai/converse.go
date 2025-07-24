package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	openairt "github.com/WqyJh/go-openai-realtime"
	"github.com/sashabaranov/go-openai"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"go.uber.org/zap/buffer"
	"google.golang.org/protobuf/types/known/structpb"
	"io"
	"log"
	"time"
)

func (s *Session) Converse(debugWriter io.Writer, stream providers.ConverseStream) error {
	flowCtx, cancel := context.WithCancel(s.fm.WithConnection(stream.Context(), s.flowConnection))
	defer cancel()
	ctx := stream.Context()

	conn, err := s.cli.Connect(ctx, openairt.WithModel(s.params.Model))
	if err != nil {
		s.log.Error(err.Error())
		return err
	}

	s.SessionLog.Start()
	defer func() {
		conn.Close()
		cancel()

		if err != nil && err.Error() == "rpc error: code = Canceled desc = context canceled" {
			err = nil
		}
		s.SessionLog.Usage = map[string]any{
			"totalTokens": s.totalToken,
		}
		s.SessionLog.Stop(err)
		s.log.Debug("conversation closed")
	}()

	connected := false

	// Full response
	responseHandler := func(ctx context.Context, event openairt.ServerEvent) {
		if event.ServerEventType() == openairt.ServerEventTypeResponseAudioTranscriptDelta {
			return
		}
		if event.ServerEventType() == openairt.ServerEventTypeSessionCreated {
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
					s.log.Error(err.Error(), wlog.Err(err))
				}

				// ВАЖЛИВО: Тепер, коли ми додали повідомлення в контекст,
				// явно просимо модель згенерувати відповідь.
				// Це і є тригер, який змусить її говорити першою.
				modalities := []openairt.Modality{openairt.ModalityText, openairt.ModalityAudio}
				if s.params.TextBot {
					modalities = []openairt.Modality{openairt.ModalityText}
				}
				err = conn.SendMessage(ctx, openairt.ResponseCreateEvent{
					Response: openairt.ResponseCreateParams{
						Modalities: modalities,
					},
				})
			}

			connected = true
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
			if s.params.TranscribeVar != "" {
				stream.Send(&ai_bots.ConverseResponse{
					Variables: map[string]string{
						s.params.TranscribeVar: s.SessionLog.Transcripts.Text(),
					},
				})
			}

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
			if s.params.TranscribeVar != "" {
				stream.Send(&ai_bots.ConverseResponse{
					Variables: map[string]string{
						s.params.TranscribeVar: s.SessionLog.Transcripts.Text(),
					},
				})
			}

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

		case openairt.ServerEventTypeResponseFunctionCallArgumentsDone:
			msg := event.(openairt.ResponseFunctionCallArgumentsDoneEvent)
			go s.execFn(flowCtx, &msg)
		}

	}

	// Log handler
	logHandler := func(ctx context.Context, event openairt.ServerEvent) {
		switch event.ServerEventType() {
		case openairt.ServerEventTypeResponseAudioTranscriptDelta:
			return
		case openairt.ServerEventTypeError:
			s.log.Error(event.(openairt.ErrorEvent).Error.Message)
			s.SessionLog.Error(errors.New(event.(openairt.ErrorEvent).Error.Message))
		default:
			fmt.Printf("[receive] %s\n", event.ServerEventType())
		}
	}

	connHandler := openairt.NewConnHandler(ctx, conn, responseHandler, logHandler)
	connHandler.Start()

	t := true

	cs := openairt.ClientSession{
		Modalities:        nil,
		Instructions:      s.params.Instructions,
		Voice:             openairt.VoiceShimmer,
		InputAudioFormat:  openairt.AudioFormatPcm16,
		OutputAudioFormat: openairt.AudioFormatPcm16,
		InputAudioTranscription: &openairt.InputAudioTranscription{
			Model:    openai.Whisper1,
			Language: s.params.Language,
		},
		TurnDetection: &openairt.ClientTurnDetection{
			Type: openairt.ClientTurnDetectionTypeServerVad,
			TurnDetectionParams: openairt.TurnDetectionParams{
				Threshold:         0.5,
				PrefixPaddingMs:   300,
				SilenceDurationMs: 500,
				CreateResponse:    &t,
				InterruptResponse: &t,
			},
		},
		Tools:                    nil,
		ToolChoice:               openairt.ToolChoiceAuto,
		Temperature:              &s.params.Temperature,
		InputAudioNoiseReduction: nil,
	}

	if s.params.MaxResponseOutputTokens > 0 {
		cs.MaxOutputTokens = openairt.IntOrInf(s.params.MaxResponseOutputTokens)
	}

	if s.params.TurnDetection != nil {
		if s.params.TurnDetection.Threshold > 0.0 {
			cs.TurnDetection.Threshold = float64(s.params.TurnDetection.Threshold)
		}

		if s.params.TurnDetection.PrefixPaddingMs > 0 {
			cs.TurnDetection.PrefixPaddingMs = int(s.params.TurnDetection.PrefixPaddingMs)
		}

		if s.params.TurnDetection.SilenceDurationMs > 0 {
			cs.TurnDetection.SilenceDurationMs = int(s.params.TurnDetection.SilenceDurationMs)
		}
	}

	if s.params.TextBot {
		cs.Modalities = []openairt.Modality{openairt.ModalityText}
	} else {
		cs.Modalities = []openairt.Modality{openairt.ModalityText, openairt.ModalityAudio}
	}

	if s.params.Functions != nil {
		err = json.Unmarshal(s.params.Functions, &cs.Tools)
		if err != nil {
			return err
		}

		for i, _ := range cs.Tools {
			cs.Tools[i].Type = openairt.ToolTypeFunction
		}
	}

	err = conn.SendMessage(ctx, openairt.SessionUpdateEvent{
		Session: cs,
	})
	if err != nil {
		log.Fatal(err)
	}

	var buf buffer.Buffer
	var message *ai_bots.ConverseRequest
	var i int
	var e error
	for {

		select {
		case msg := <-s.responseChan:
			switch data := msg.(type) {
			case *openairt.MessageItem:
				err = conn.SendMessage(ctx, openairt.ConversationItemCreateEvent{
					Item: *data,
				})
				if err != nil {
					s.log.Error(err.Error(), wlog.Err(err))
				}
				modalities := []openairt.Modality{openairt.ModalityText, openairt.ModalityAudio}
				if s.params.TextBot {
					modalities = []openairt.Modality{openairt.ModalityText}
				}
				err = conn.SendMessage(ctx, openairt.ResponseCreateEvent{
					Response: openairt.ResponseCreateParams{
						Modalities: modalities,
					},
				})
			default:
			}

		default:

		}
		message, err = stream.Recv()
		if err != nil {
			return err
		}

		if !connected {
			continue
		}

		switch data := message.RequestType.(type) {
		case *ai_bots.ConverseRequest_Input:
			switch input := data.Input.Data.(type) {
			case *ai_bots.Input_AudioData:

				i, e = buf.Write(input.AudioData)
				if e != nil {
					panic(e.Error())
				}
				if i != len(input.AudioData) {
					panic(1)
				}
				if buf.Len() < 16000 {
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

		if s.exit {
			s.log.Debug("handle exit")
			return err
		}
	}
}

func (g *Session) execFn(flowCtx context.Context, f *openairt.ResponseFunctionCallArgumentsDoneEvent) {
	g.log.Debug("call function",
		wlog.String("function", f.Name),
		wlog.Any("args", f.Arguments),
	)
	g.SessionLog.FunctionCalls.Push(map[string]any{
		"calls": f,
		"time":  time.Now(),
	})
	var args *structpb.Struct

	if f.Arguments != "" {
		var js map[string]any
		err := json.Unmarshal([]byte(f.Arguments), &js)
		if err != nil {
			g.log.Error(err.Error(), wlog.Err(err))
			return
		}
		args, _ = structpb.NewStruct(js)
	}

	r := &workflow.BotExecuteRequest{
		DialogId: g.id,
		Data: &workflow.BotExecuteRequest_Function_{
			Function: &workflow.BotExecuteRequest_Function{
				Name: f.Name,
				Args: args,
			},
		},
	}

	res, err := g.fm.Api().BotExecute(flowCtx, r)
	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	if flowCtx.Err() != nil {
		err = flowCtx.Err()
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	var js []byte
	js, err = json.Marshal(res.Response.AsMap())
	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	msg := openairt.MessageItem{
		Type:   openairt.MessageItemTypeFunctionCallOutput,
		CallID: f.CallID,
		Output: string(js),
	}

	g.SessionLog.FunctionResp.Push(map[string]any{
		"response": msg,
		"time":     time.Now(),
	})

	g.responseChan <- &msg

	if res.Exit {
		g.SetStopping()
	}
}

func (s *Session) SetStopping() {
	s.exit = true
}
