package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"google.golang.org/protobuf/types/known/structpb"
	"io"
	"strings"
	"time"
)

var (
	// defaultGeminiModel = "gemini-2.5-flash-exp-native-audio-thinking-dialog"
	// defaultGeminiModel = "gemini-2.5-flash-preview-native-audio-dialog"
	defaultGeminiModel = "gemini-2.0-flash-live-001"
)

type Provider struct {
	fm  *flow.Manager
	log *wlog.Logger
}

func New(fm *flow.Manager, log *wlog.Logger) *Provider {
	return &Provider{
		fm:  fm,
		log: log,
	}
}

func (p *Provider) Name() string {
	return Name
}

type Transcript struct {
	val  string
	name string
	time time.Time
	log  *wlog.Logger
}

func (t *Transcript) Reset() map[string]any {
	log := map[string]any{
		"time": t.time,
		"text": t.val,
		"name": t.name,
	}
	t.log.Debug(fmt.Sprintf("%s say: %s", t.name, t.val))
	t.val = ""
	t.time = time.Now()
	return log
}

func (t *Transcript) Live(v string) {
	t.val += v
	t.time = time.Now()
}

// Session manages a single voice conversation with the Gemini API.
// It handles the entire lifecycle, from connection to termination,
// including audio streaming, tool calls, and logging.
type Session struct {
	fm               *flow.Manager
	log              *wlog.Logger
	id               string
	responseChan     chan any // Channel for asynchronous responses from tool calls.
	cli              *Client
	flowConnection   string
	params           Params
	SessionLog       model.SessionLog
	inputTranscript  Transcript // Accumulates user's speech.
	outputTranscript Transcript // Accumulates model's speech.
	partsText        string
	writeChan        chan genai.LiveRealtimeInput
	closeChan        chan error
}

func (g *Session) Id() string {
	return g.id
}

func (g *Session) Log() *model.SessionLog {
	return &g.SessionLog
}

func (g *Session) Close() {
	close(g.closeChan)
	close(g.responseChan)
	close(g.writeChan)
}

// Converse is the main entry point for handling a voice conversation.
// It establishes a connection to the Gemini Live API, configures the session,
// and starts the goroutines for reading and writing audio and API messages.
func (g *Session) Converse(debugWriter io.Writer, stream providers.ConverseStream) error {
	var session *genai.Session
	var err error

	g.log.Debug("starting gemini: " + g.params.String())

	flowCtx, cancel := context.WithCancel(g.fm.WithConnection(stream.Context(), g.flowConnection))

	g.SessionLog.Start()
	defer func() {
		cancel()
		if session != nil {
			_ = session.Close()
			g.log.Info("session closed")
		}
		g.Close()
		g.SessionLog.Stop(err)
	}()

	//var seed int32 = 37
	request := &genai.LiveConnectConfig{
		HTTPOptions:              nil,
		ResponseModalities:       nil,
		Temperature:              nil,
		TopP:                     nil,
		TopK:                     nil,
		MaxOutputTokens:          0,
		Seed:                     nil,
		OutputAudioTranscription: &genai.AudioTranscriptionConfig{},
		InputAudioTranscription:  &genai.AudioTranscriptionConfig{},
		MediaResolution:          genai.MediaResolution(g.params.MediaResolution),
		SpeechConfig: &genai.SpeechConfig{
			VoiceConfig:             nil,
			MultiSpeakerVoiceConfig: nil,
			LanguageCode:            g.params.Language,
		},
		EnableAffectiveDialog: nil,
		SystemInstruction: &genai.Content{
			Parts: make([]*genai.Part, 0, len(g.params.SystemcInstruction.Parts)),
			Role:  g.params.SystemcInstruction.Role,
		},
		Tools:                    nil,
		SessionResumption:        nil,
		RealtimeInputConfig:      nil,
		ContextWindowCompression: nil,
		//Proactivity: &genai.ProactivityConfig{
		//	ProactiveAudio: genai.Ptr[bool](true),
		//},
	}

	if g.params.TextBot {
		request.ResponseModalities = []genai.Modality{genai.ModalityText}
	} else {
		request.ResponseModalities = []genai.Modality{genai.ModalityAudio}
	}

	for _, p := range g.params.SystemcInstruction.Parts {
		request.SystemInstruction.Parts = append(request.SystemInstruction.Parts, &genai.Part{
			Thought: p.Thought,
			Text:    p.Text,
		})
	}

	if g.params.Temperature > 0 {
		request.Temperature = genai.Ptr[float32](g.params.Temperature)
	}

	if g.params.VoiceName != "" {
		request.SpeechConfig.VoiceConfig = &genai.VoiceConfig{
			PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
				VoiceName: g.params.VoiceName, //  Puck, Charon, Kore, Fenrir, Aoede, Leda, Orus и Zephyr
			},
		}
	}

	if g.params.SessionResumption != nil {
		request.SessionResumption = &genai.SessionResumptionConfig{
			Handle:      g.params.SessionResumption.Handle,
			Transparent: g.params.SessionResumption.Transparent,
		}
	}

	lf := len(g.params.Tools)
	if lf > 0 {
		var fd []*genai.FunctionDeclaration
		_ = json.Unmarshal(g.params.Tools, &fd)
		request.Tools = []*genai.Tool{
			{
				FunctionDeclarations: fd,
			},
		}
		for _, function := range request.Tools[0].FunctionDeclarations {
			g.log.Debug("register function: "+function.Name, wlog.String("function", function.Name),
				wlog.String("description", function.Description),
			)
		}
	}

	session, err = g.cli.Live.Connect(stream.Context(), g.params.Model, request)
	if err != nil {
		g.log.Error("connect to model error", wlog.Err(err))
		return err
	}

	g.log.Debug("connect to model success")

	if g.params.StartMessage != "" {
		err = session.SendRealtimeInput(genai.LiveSendRealtimeInputParameters{
			Text: g.params.StartMessage,
		})
		if err != nil {
			return err
		}
	}

	go g.readGemini(flowCtx, stream, session)
	go g.readStream(debugWriter, stream)

	for {
		select {
		case err = <-g.closeChan:
			return err

		case r := <-g.writeChan:
			err = session.SendRealtimeInput(r)
			if err != nil {
				g.log.Error("send data error", wlog.Err(err))
				return err
			}

		case r := <-g.responseChan:
			switch resp := r.(type) {
			case *genai.FunctionResponse:
				err = session.SendToolResponse(genai.LiveToolResponseInput{
					FunctionResponses: []*genai.FunctionResponse{resp},
				})

				if err != nil {
					g.log.Error("send tool response error", wlog.Err(err))
					break
				}
				g.SessionLog.FunctionResp.Push(map[string]any{
					"response": resp,
					"time":     time.Now(),
				})

			case genai.LiveRealtimeInput:
				err = session.SendRealtimeInput(resp)
				if err != nil {
					g.log.Error("send live realtime input error", wlog.Err(err))
					break
				}
			}
		}
	}
}

// readAudio continuously receives audio from the client stream and forwards it to the Gemini API.
// It also checks for and sends any pending asynchronous responses from tool calls.
func (g *Session) readStream(debugWriter io.Writer, stream providers.ConverseStream) {
	var err error
	var message *ai_bots.ConverseRequest
	defer g.log.Debug("close readStream")
	defer func() {
		g.closeChan <- err
	}()

	for {
		message, err = stream.Recv()
		if err != nil {
			if err != io.EOF {
				g.log.Error("receive message error: ", wlog.Err(err))
			} else {
				err = nil
			}
			return
		}

		switch data := message.RequestType.(type) {
		case *ai_bots.ConverseRequest_Input:

			switch input := data.Input.Data.(type) {
			case *ai_bots.Input_TextData:
				g.writeChan <- genai.LiveRealtimeInput{
					Text: input.TextData,
				}
				g.inputTranscript.Live(input.TextData)
				g.SessionLog.Transcripts.Push(g.inputTranscript.Reset())

			case *ai_bots.Input_AudioData:
				g.writeChan <- genai.LiveRealtimeInput{
					Media: &genai.Blob{
						DisplayName: "",
						Data:        input.AudioData,
						MIMEType:    "audio/pcm;rate=16000", // "audio/pcm;rate=16000"
					},
				}

				if debugWriter != nil {
					_, err = debugWriter.Write(input.AudioData)
					if err != nil {
						return
					}
				}
			}

		}
	}
}

// readGemini continuously receives messages from the Gemini API and processes them.
// This includes handling model-generated content (audio, text), tool calls, and various status updates.
func (g *Session) readGemini(flowCtx context.Context, stream providers.ConverseStream, session *genai.Session) {
	var message *genai.LiveServerMessage
	var err error

	defer g.log.Debug("close readGemini")

	var turnComplete chan struct{}
	var partsTimeout chan struct{}

	cancelPartTimeout := func() {
		if partsTimeout != nil {
			close(partsTimeout)
			partsTimeout = nil
		}
	}

	defer cancelPartTimeout()

	for {
		message, err = session.Receive()

		if turnComplete != nil {
			close(turnComplete)
			turnComplete = nil
		}

		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				g.log.Error("receive message error", wlog.Err(err))
			}
			break
		}

		if message.ToolCall != nil {
			for _, f := range message.ToolCall.FunctionCalls {
				go g.execFn(flowCtx, f)
				g.SessionLog.FunctionCalls.Push(map[string]any{
					"calls": f,
					"time":  time.Now(),
				})
			}
		}

		// Optional. Notification for the client that a previously issued `ToolCallMessage`
		// with the specified `id`s should have been not executed and should be cancelled.
		if message.ToolCallCancellation != nil {
			// TODO cancel execFn
			fmt.Println("ToolCallCancellation: ", message.ToolCallCancellation)
		}

		// Optional. Usage metadata about model response(s).
		if message.UsageMetadata != nil {
			fmt.Println("UsageMetadata: ", message.UsageMetadata)
		}

		// Optional. Update of the session resumption state.
		if message.SessionResumptionUpdate != nil {
			fmt.Println("SessionResumptionUpdate: ", message.SessionResumptionUpdate)
		}

		// Optional. Server will disconnect soon.
		if message.GoAway != nil {
			fmt.Println("GoAway: ", message.GoAway)
		}

		// Optional. Content generated by the model in response to client messages.
		if message.ServerContent != nil {
			// Це основний контент, згенерований моделлю (текст, аудіо, виклики інструментів)
			// і важливі статуси, пов'язані з цим контентом.

			// 1. Обробка згенерованого контенту (текст, аудіо, інструменти)
			if message.ServerContent.ModelTurn != nil {
				// 'ModelTurn' містить фактичні частини контенту, згенеровані моделлю.
				for _, part := range message.ServerContent.ModelTurn.Parts {
					if part.VideoMetadata != nil {

					}
					if part.Thought {

					}

					if part.InlineData != nil {
						_ = stream.Send(&ai_bots.ConverseResponse{
							AudioData: part.InlineData.Data,
						})
					}
					if part.Text != "" {
						//fmt.Println("Text: ", part.Text)
						g.partsText += part.Text
						cancelPartTimeout()

						partsTimeout = providers.Schedule(func() {
							g.log.Debug(fmt.Sprintf("send text: %s", g.partsText))
							err = stream.Send(&ai_bots.ConverseResponse{
								TextData: g.partsText,
							})
							g.outputTranscript.Live(g.partsText)
							g.SessionLog.Transcripts.Push(g.outputTranscript.Reset())

							g.partsText = ""

						}, time.Second)
					}

					if part.FunctionCall != nil {
						fmt.Println("FunctionCall: ", part.FunctionCall)
					}

					if part.FunctionResponse != nil {
						fmt.Println("FunctionResponse: ", part.FunctionResponse)
					}
				}
			}

			// 2. Обробка статусів генерації та потоку
			if message.ServerContent.Interrupted {
				// Дія: Це дуже важливий сигнал для телефонії!
				// Це означає, що користувач почав говорити, поки модель генерувала відповідь.
				// Вам потрібно:
				//   а) Негайно зупинити будь-яке відтворення аудіо (Text-to-Speech або Native Audio Output),
				//      яке йде до користувача.
				//   б) Очистити буфери вихідного аудіо.
				//   в) Готуватися до обробки нового входу від користувача (можливо, скинути ASR контекст).
				g.log.Debug("SERVER CONTENT STATUS: Model generation was interrupted by client.")
				stream.Send(&ai_bots.ConverseResponse{
					StopTalk: true,
				})
			}

			if message.ServerContent.GenerationComplete {
				fmt.Println("SERVER CONTENT STATUS: Model has finished generating all content for this turn.")
				var first, second *Transcript
				if g.inputTranscript.time.Before(g.outputTranscript.time) {
					first = &g.inputTranscript
					second = &g.outputTranscript
				} else {
					first = &g.outputTranscript
					second = &g.inputTranscript
				}

				if first.val != "" {
					g.SessionLog.Transcripts.Push(first.Reset())
				}
				if second.val != "" {
					g.SessionLog.Transcripts.Push(second.Reset())
				}

				//if g.outputTranscript.val != "" {
				//	g.SessionLog.OutputTranscript.Push(g.outputTranscript.Reset())
				//}
				//if g.inputTranscript.val != "" { // TODO
				//	g.SessionLog.InputTranscript.Push(g.inputTranscript.Reset())
				//}
				// Дія: Це означає, що модель завершила генерацію всіх частин своєї відповіді.
				// Вам не потрібно більше очікувати текстових або аудіо-блобів для поточного "висловлювання".
				// Якщо ви буферуєте аудіо, це сигнал, що можна почати відтворення всього згенерованого.
				// Якщо модель чекає на завершення відтворення перед наступним кроком, цей прапор буде встановлено
				// лише після того, як модель переконається, що відтворення завершено.
			}

			if message.ServerContent.TurnComplete {
				for _, e := range g.params.Events {
					if e.Name == "turnComplete" {
						turnComplete = providers.Schedule(func() {
							g.timeoutFn(flowCtx, e.Name)
						}, e.Timeout)
					}
				}
				// тут запуск таймера
				fmt.Println("SERVER CONTENT STATUS: Model's turn is complete. Awaiting more client messages.")
				// Дія: Це означає, що модель завершила свою поточну "чергу" розмови.
				// Вона більше не генеруватиме контент, доки не отримає новий вхід від клієнта.
				// Це може бути встановлено разом з `GenerationComplete` або після `Interrupted`.
				// Якщо ви використовуєте VAD (Voice Activity Detection) і функцію "push-to-talk",
				// це сигнал, що можна знову активувати мікрофон для користувача.
				// Це також хороший момент, щоб перевірити, чи немає незавершених tool calls.
			}

			// 3. Обробка транскрипції входу/виходу
			if message.ServerContent.InputTranscription != nil {
				// Це транскрипція мови, яку розпізнала модель з вхідного аудіо.
				//fmt.Printf("InputTranscription: %+v\n", message.ServerContent.InputTranscription)
				g.inputTranscript.Live(message.ServerContent.InputTranscription.Text)
				//g.inputTranscript += message.ServerContent.InputTranscription.Text
				// Дія: Використовуйте для відображення оператору або для внутрішнього логування.
			}

			if message.ServerContent.OutputTranscription != nil {
				//fmt.Printf("OutputTranscription: %+v\n", message.ServerContent.OutputTranscription)
				// Це транскрипція аудіо, згенерованого моделлю (якщо ви отримуєте Native Audio Output).
				// Це дозволяє перевірити, що модель "сказала" у випадку аудіо виходу.
				g.outputTranscript.Live(message.ServerContent.OutputTranscription.Text)

				//g.outputTranscript += message.ServerContent.OutputTranscription.Text
				//fmt.Printf("Output Transcription: \"%s\" (IsFinal: %t)\n",
				//	message.ServerContent.OutputTranscription.Text,
				//	message.ServerContent.OutputTranscription.Finished)
				// Дія: Корисно для логування, аналізу діалогів та налагодження.
			}

			// 4. Додаткові метадані
			if message.ServerContent.GroundingMetadata != nil {
				fmt.Printf("Grounding Metadata: %+v\n", message.ServerContent.GroundingMetadata)
				// Дія: Якщо ви використовуєте функціонал "grounding" (наприклад, пошук інформації з наданих документів),
				// ці метадані нададуть інформацію про те, які джерела були використані.
			}

			if message.ServerContent.URLContextMetadata != nil {
				fmt.Printf("URL Context Metadata: %+v\n", message.ServerContent.URLContextMetadata)
				// Дія: Подібно до grounding, але для URL-контексту.
			}
		}

	}
}

func (g *Session) execFn(flowCtx context.Context, f *genai.FunctionCall) {
	g.log.Debug("call function",
		wlog.String("function", f.Name),
		wlog.Any("args", f.Args),
	)
	var args *structpb.Struct

	if f.Args != nil {
		args, _ = structpb.NewStruct(f.Args)
	}

	r := &workflow.VoiceBotExecuteRequest{
		DialogId: g.id,
		Data: &workflow.VoiceBotExecuteRequest_Function_{
			Function: &workflow.VoiceBotExecuteRequest_Function{
				Name: f.Name,
				Args: args,
			},
		},
	}

	res, err := g.fm.Api().VoiceBotExecute(flowCtx, r)
	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	if flowCtx.Err() != nil {
		err = flowCtx.Err()
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	scheduling := genai.FunctionResponseSchedulingUnspecified
	if res.Scheduling != "" {
		scheduling = genai.FunctionResponseScheduling(res.Scheduling)
	}

	g.responseChan <- &genai.FunctionResponse{
		WillContinue: &res.WillContinue,
		Scheduling:   scheduling,
		ID:           f.ID,
		Name:         f.Name,
		Response:     res.Response.AsMap(),
	}
}

func (g *Session) timeoutFn(flowCtx context.Context, name string) {
	g.log.Debug("call timeout function")

	r := &workflow.VoiceBotExecuteRequest{
		DialogId: g.id,
		Data: &workflow.VoiceBotExecuteRequest_Timeout_{
			Timeout: &workflow.VoiceBotExecuteRequest_Timeout{
				Event: name,
			},
		},
	}

	res, err := g.fm.Api().VoiceBotExecute(flowCtx, r)
	if err != nil {
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}
	if flowCtx.Err() != nil {
		err = flowCtx.Err()
		g.log.Error(err.Error(), wlog.Err(err))
		return
	}

	mres := res.Response.AsMap()
	if v, ok := mres["output"]; ok {
		g.responseChan <- genai.LiveRealtimeInput{
			AudioStreamEnd: false,
			Text:           fmt.Sprintf("%v", v),
		}
	}

	return
}
