package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	openairt "github.com/WqyJh/go-openai-realtime"
	"github.com/sashabaranov/go-openai"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"go.uber.org/zap/buffer"
	"log"
	"os"
)

const (
	Name = "openai"
)

type VoiceSession struct {
	SessionLog model.SessionLog
}

func (g *VoiceSession) Id() string {
	return "todo"
}

func (g *VoiceSession) Log() *model.SessionLog {
	return &g.SessionLog
}

func Voice(v providers.VoiceService, fm *flow.Manager, stream ai_bots.VoiceBot_ConverseServer, in any) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := openairt.NewClient(os.Getenv("OPENAI_API_KEY"))
	conn, err := client.Connect(ctx, openairt.WithModel(openairt.GPT4oRealtimePreview20241001))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	//sendAudio := false

	responseDeltaHandler := func(ctx context.Context, event openairt.ServerEvent) {
		fmt.Println("responseDeltaHandler ", event.ServerEventType(), event)
		switch event.ServerEventType() {
		case openairt.ServerEventTypeConversationItemInputAudioTranscriptionFailed:
			fmt.Println(event)

		case openairt.ServerEventTypeResponseAudioTranscriptDelta:
			// ignore
		case openairt.ServerEventTypeResponseAudioTranscriptDone:
			fmt.Printf("[response] %s\n", event.(openairt.ResponseAudioTranscriptDoneEvent).Transcript)
		}
	}

	// Full response
	responseHandler := func(ctx context.Context, event openairt.ServerEvent) {
		fmt.Println("[response]")
		switch event.ServerEventType() {
		case openairt.ServerEventTypeConversationItemInputAudioTranscriptionCompleted:
			question := event.(openairt.ConversationItemInputAudioTranscriptionCompletedEvent).Transcript
			fmt.Printf("\n[question] %s\n", question)
		case openairt.ServerEventTypeResponseDone:
			fmt.Print("\n> ")
		}
	}

	// Log handler
	logHandler := func(ctx context.Context, event openairt.ServerEvent) {
		fmt.Printf("[%s]\n", event.ServerEventType())

		switch event.ServerEventType() {
		case openairt.ServerEventTypeError,
			openairt.ServerEventTypeSessionUpdated:
			data, err := json.Marshal(event)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("[%s] %s\n", event.ServerEventType(), string(data))
		}
	}

	// Audio response
	audioResponseHandler := func(ctx context.Context, event openairt.ServerEvent) {
		fmt.Println("\n[audio response] ", event.ServerEventType())
		switch event.ServerEventType() {
		case openairt.ServerEventTypeResponseAudioDelta:
			msg := event.(openairt.ResponseAudioDeltaEvent)
			log.Printf("audioResponseHandler: %v", msg.ResponseID)
			data, err := base64.StdEncoding.DecodeString(msg.Delta)
			if err != nil {
				log.Fatal(err)
			}

			stream.Send(&ai_bots.AudioResponse{
				AudioData: data,
			})
		case openairt.ServerEventTypeResponseAudioDone:
			fmt.Println("ServerEventTypeResponseAudioDone")
		}
	}

	connHandler := openairt.NewConnHandler(ctx, conn, logHandler, responseHandler, responseDeltaHandler, audioResponseHandler)
	connHandler.Start()

	t := true
	f := false

	err = conn.SendMessage(ctx, openairt.SessionUpdateEvent{
		Session: openairt.ClientSession{
			Modalities: []openairt.Modality{
				openairt.ModalityAudio, openairt.ModalityText,
			},
			Voice:             openairt.VoiceShimmer,
			OutputAudioFormat: openairt.AudioFormatPcm16,
			InputAudioTranscription: &openairt.InputAudioTranscription{
				Model: openai.Whisper1,
			},
			Instructions: "You are a helpful assistant.",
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
			ToolChoice: openairt.ToolChoiceAuto,
			//MaxOutputTokens: 4000,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	err = conn.SendMessage(ctx, openairt.ConversationItemCreateEvent{
		Item: openairt.MessageItem{
			Role: openairt.MessageRoleUser,
			Type: openairt.MessageItemTypeMessage,
			Content: []openairt.MessageContentPart{
				{
					Type: openairt.MessageContentTypeInputText,
					Text: "Hello, how are you?",
				},
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	var buf buffer.Buffer

	for {
		voiceMessage, err := stream.Recv()
		if err != nil {
			return err
		}

		switch data := voiceMessage.Data.(type) {
		case *ai_bots.AudioRequest_Audiodata:
			_, e := buf.Write(data.Audiodata.AudioBytes)
			if e != nil {
				panic(e.Error())
			}
			if buf.Len() < 1024*10 {
				continue
			}

			base64Audio := base64.StdEncoding.EncodeToString(buf.Bytes())
			buf.Reset()

			conn.SendMessage(ctx, openairt.InputAudioBufferAppendEvent{
				Audio: base64Audio,
			})
			fmt.Println("[audio] ", len(base64Audio))
			//conn.SendMessage(ctx, openairt.InputAudioBufferCommitEvent{})
			//conn.SendMessage(ctx, openairt.ResponseCreateEvent{
			//	Response: openairt.ResponseCreateParams{
			//		Modalities: []openairt.Modality{openairt.ModalityText, openairt.ModalityAudio},
			//	},
			//})
		}
	}
}
