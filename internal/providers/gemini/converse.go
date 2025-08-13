package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"google.golang.org/genai"
	"google.golang.org/protobuf/types/known/structpb"
	"io"
	"strings"
	"sync"
	"time"
)

var (
	// defaultGeminiModel = "gemini-2.5-flash-exp-native-audio-thinking-dialog"
	// defaultGeminiModel = "gemini-2.5-flash-preview-native-audio-dialog"
	defaultGeminiModel = "gemini-2.0-flash-live-001"
)

func (g *Session) Converse(debugWriter io.Writer, stream providers.ConverseStream) error {
	var session *genai.Session
	var err error

	wg := &sync.WaitGroup{}

	g.log.Debug("starting gemini: " + g.params.String())

	flowCtx, cancel := context.WithCancel(g.fm.WithConnection(stream.Context(), g.flowConnection))

	g.SessionLog.Start()
	defer func() {
		g.exit = true
		cancel()
		if session != nil {
			_ = session.Close()
			g.log.Info("session closed")
		}
		wg.Wait()
		g.Close()
		// TODO

		if err != nil && err.Error() == "rpc error: code = Canceled desc = context canceled" {
			err = nil
		}
		g.SessionLog.Usage = map[string]any{
			"totalTokens": g.totalToken,
		}
		g.SessionLog.Stop(err)
		g.log.Debug("converse closed")
	}()

	//var seed int32 = 37
	request := &genai.LiveConnectConfig{
		HTTPOptions:        nil,
		ResponseModalities: nil,
		Temperature:        nil,
		TopP:               nil,
		TopK:               nil,
		MaxOutputTokens:    0,
		MediaResolution:    genai.MediaResolution(g.params.MediaResolution),
		Seed:               nil,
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
		InputAudioTranscription:  &genai.AudioTranscriptionConfig{},
		OutputAudioTranscription: &genai.AudioTranscriptionConfig{},
		//RealtimeInputConfig: &genai.RealtimeInputConfig{
		//	AutomaticActivityDetection: &genai.AutomaticActivityDetection{
		//		Disabled:                 false,
		//		StartOfSpeechSensitivity: genai.StartSensitivityLow,
		//		EndOfSpeechSensitivity:   genai.EndSensitivityLow,
		//		PrefixPaddingMs:          genai.Ptr[int32](300),
		//		SilenceDurationMs:        genai.Ptr[int32](500),
		//	},
		//ActivityHandling: genai.ActivityHandlingStartOfActivityInterrupts,
		//TurnCoverage:     genai.TurnCoverageTurnFinishesAfterResponse,
		//},
		ContextWindowCompression: nil,
		//Proactivity: &genai.ProactivityConfig{
		//	ProactiveAudio: genai.Ptr[bool](true),
		//},
	}

	if g.params.VAD != nil {
		vad := &genai.AutomaticActivityDetection{
			Disabled:                 false,
			StartOfSpeechSensitivity: genai.StartSensitivity(g.params.VAD.StartOfSpeechSensitivity),
			EndOfSpeechSensitivity:   genai.EndSensitivity(g.params.VAD.EndOfSpeechSensitivity),
		}

		if g.params.VAD.SilenceDurationMs != nil {
			vad.SilenceDurationMs = g.params.VAD.SilenceDurationMs
		}

		if g.params.VAD.PrefixPaddingMs != nil {
			vad.PrefixPaddingMs = g.params.VAD.PrefixPaddingMs
		}

		request.RealtimeInputConfig = &genai.RealtimeInputConfig{
			AutomaticActivityDetection: vad,
		}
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

		t := &genai.Tool{
			FunctionDeclarations: fd,
		}

		if g.cli.VertextAI() {
			//t.GoogleSearchRetrieval = &genai.GoogleSearchRetrieval{}
		} else {
			t.GoogleSearch = &genai.GoogleSearch{}
		}

		request.Tools = []*genai.Tool{t}
		for _, function := range request.Tools[0].FunctionDeclarations {
			g.log.Debug("register function: "+function.Name, wlog.String("function", function.Name),
				wlog.String("description", function.Description),
			)
		}
	}

	g.speechConfig = request.SpeechConfig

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

	go g.readGemini(flowCtx, wg, stream, session)
	go g.readStream(flowCtx, wg, debugWriter, stream)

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

		if g.exit {
			stream.Send(&ai_bots.ConverseResponse{
				EndConversation: true,
			})
			g.log.Debug("handle exit")
			break
		}
	}

	return err
}

// readAudio continuously receives audio from the client stream and forwards it to the Gemini API.
// It also checks for and sends any pending asynchronous responses from tool calls.
func (g *Session) readStream(ctx context.Context, wg *sync.WaitGroup, debugWriter io.Writer, stream providers.ConverseStream) {
	var err error
	var message *ai_bots.ConverseRequest
	wg.Add(1)
	defer func() {
		g.log.Debug("close readStream")
		wg.Done()
		if !g.exit { // TODO
			g.closeChan <- err
		}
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

		select {
		case <-ctx.Done():
			return
		default:

		}

		switch data := message.RequestType.(type) {
		case *ai_bots.ConverseRequest_Input:

			if g.isBotSpeaking.Load() {
				//g.log.Debug("Bot is speaking (TTS), ignoring client input.")
				continue
			}

			switch input := data.Input.Data.(type) {
			case *ai_bots.Input_TextData:
				g.writeChan <- genai.LiveRealtimeInput{
					Text: input.TextData,
				}
				g.inputTranscript.Live(input.TextData)
				g.SessionLog.Transcripts.Push(g.inputTranscript.Reset())

			case *ai_bots.Input_AudioData:
				g.writeChan <- genai.LiveRealtimeInput{
					Audio: &genai.Blob{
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
func (g *Session) readGemini(flowCtx context.Context, wg *sync.WaitGroup, stream providers.ConverseStream, session *genai.Session) {
	var message *genai.LiveServerMessage
	var err error

	wg.Add(1)
	defer func() {
		g.log.Debug("close readGemini")
		wg.Done()
	}()

	var turnComplete chan struct{}
	var partsTimeout chan struct{}

	cancelPartTimeout := func() {
		if partsTimeout != nil {
			close(partsTimeout)
			partsTimeout = nil
		}
	}

	defer cancelPartTimeout()

	wrBuff := providers.NewChunkedBuffer(11520, func(bytes []byte) {
		g.log.Debug(fmt.Sprintf("send audio: len(%d)", len(bytes)))
		stream.Send(&ai_bots.ConverseResponse{
			AudioData: bytes,
			StopTalk:  false,
		})
	})

	for {
		message, err = session.Receive()

		if turnComplete != nil {
			g.log.Debug("cancel timer")
			close(turnComplete)
			turnComplete = nil
		}

		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				g.log.Error("receive message error", wlog.Err(err))
				g.SessionLog.Error(err)
			}
			break
		}

		if message.ToolCall != nil {
			for _, f := range message.ToolCall.FunctionCalls {
				if g.exit {

					// TODO panic
					return
				}
				go g.execFn(flowCtx, f, stream)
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
			// Optional. Total token count for prompt, response candidates, and tool-use prompts(if
			// present).
			g.totalToken = int(message.UsageMetadata.TotalTokenCount)
			g.log.Debug(fmt.Sprintf("totalToken: %d", g.totalToken))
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
						//fmt.Println(len(part.InlineData.Data))
						wrBuff.Write(part.InlineData.Data)

						//_ = stream.Send(&ai_bots.ConverseResponse{
						//	AudioData: part.InlineData.Data,
						//})
					}
					if part.Text != "" && g.params.TextBot {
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
							if g.params.TranscribeVar != "" {
								stream.Send(&ai_bots.ConverseResponse{
									Variables: map[string]string{
										g.params.TranscribeVar: g.SessionLog.Transcripts.Text(),
									},
								})
							}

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
				g.log.Debug("SERVER CONTENT STATUS: Model has finished generating all content for this turn.")
				wrBuff.Flush()
				var first, second *providers.Transcript
				if g.inputTranscript.Time.Before(g.outputTranscript.Time) {
					first = &g.inputTranscript
					second = &g.outputTranscript
				} else {
					first = &g.outputTranscript
					second = &g.inputTranscript
				}

				if first.Val != "" {
					g.SessionLog.Transcripts.Push(first.Reset())
				}
				if second.Val != "" {
					g.SessionLog.Transcripts.Push(second.Reset())
				}
				if g.params.TranscribeVar != "" {
					stream.Send(&ai_bots.ConverseResponse{
						Variables: map[string]string{
							g.params.TranscribeVar: g.SessionLog.Transcripts.Text(),
						},
					})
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
						g.log.Debug("start timer")
						turnComplete = providers.Schedule(func() {
							g.log.Debug("exec timer")
							g.timeoutFn(flowCtx, e.Name)
						}, e.Timeout)
					}
				}
				// тут запуск таймера
				g.log.Debug("SERVER CONTENT STATUS: Model's turn is complete. Awaiting more client messages.")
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
				js, _ := json.Marshal(message.ServerContent.OutputTranscription)
				g.log.Debug("OutputTranscription: " + string(js))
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

func (g *Session) execFn(flowCtx context.Context, f *genai.FunctionCall, stream providers.ConverseStream) {
	g.log.Debug("call function",
		wlog.String("function", f.Name),
		wlog.Any("args", f.Args),
	)
	var args *structpb.Struct

	if f.Args != nil {
		args, _ = structpb.NewStruct(f.Args)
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

	scheduling := genai.FunctionResponseSchedulingUnspecified
	if res.Scheduling != "" {
		scheduling = genai.FunctionResponseScheduling(res.Scheduling)
	}

	if res.Tts != nil && len(res.Tts.Text) > 0 {
		var audioData []byte
		g.isBotSpeaking.Store(true)
		defer g.isBotSpeaking.Store(false)

		audioData, err = g.generateAudio(flowCtx, res.Tts)
		if err != nil {
			g.log.Error(err.Error(), wlog.Err(err))
		} else {
			if res.Tts.StopTalk {
				stream.Send(&ai_bots.ConverseResponse{
					StopTalk: true,
				})
			}
			g.sendAudioData(audioData, stream)
		}
	}

	e := &genai.FunctionResponse{
		ID:       f.ID,
		Name:     f.Name,
		Response: res.Response.AsMap(),
	}

	if res.WillContinue {
		e.WillContinue = genai.Ptr[bool](true)
	}

	if !g.cli.VertextAI() {
		e.Scheduling = scheduling
	}

	g.responseChan <- e

	if res.Exit {
		g.SetStopping()
	}
}

func (g *Session) timeoutFn(flowCtx context.Context, name string) {
	g.log.Debug("call timeout function")

	r := &workflow.BotExecuteRequest{
		DialogId: g.id,
		Data: &workflow.BotExecuteRequest_Timeout_{
			Timeout: &workflow.BotExecuteRequest_Timeout{
				Event: name,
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

	mres := res.Response.AsMap()
	if v, ok := mres["output"]; ok {
		g.responseChan <- genai.LiveRealtimeInput{
			AudioStreamEnd: false,
			Text:           fmt.Sprintf("%v", v),
		}
	}

	if res.Exit {
		g.SetStopping()
	}

	return
}

func (g *Session) generateAudio(flowCtx context.Context, tts *workflow.BotExecuteResponse_TTS) ([]byte, error) {
	res, err := g.cli.Models.GenerateContent(flowCtx, tts.Model, []*genai.Content{
		{
			Parts: []*genai.Part{
				{
					Text: tts.Text,
				},
			},
			Role: "",
		},
	}, &genai.GenerateContentConfig{
		ResponseModalities: []string{"AUDIO"},
		MediaResolution:    "",
		SpeechConfig:       g.speechConfig,
	})

	if err != nil {
		return nil, err
	}

	if len(res.Candidates) > 0 && res.Candidates[0].Content != nil &&
		len(res.Candidates[0].Content.Parts) > 0 && res.Candidates[0].Content.Parts[0].InlineData != nil {
		return res.Candidates[0].Content.Parts[0].InlineData.Data, nil
	}

	return nil, nil
}

func (g *Session) sendAudioData(audioData []byte, stream providers.ConverseStream) {
	dataLength := len(audioData)
	const chunkSize = 3000
	var end int
	if dataLength > 0 {
		for i := 0; i < dataLength; i += chunkSize {
			end = i + chunkSize
			if end > dataLength {
				end = dataLength
			}
			if err := stream.Send(&ai_bots.ConverseResponse{AudioData: audioData[i:end]}); err != nil {
				g.log.Error("failed to send TTS audio chunk", wlog.Err(err))
				break
			}
		}
	}
}
