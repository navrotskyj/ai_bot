package openai

import (
	"encoding/json"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"time"
)

const (
	Name = "openai"
)

type ClientConfig struct {
	ApiKey string `json:"apiKey"`
}

type SessionResumption struct {
	Handle      string `json:"handle"`
	Transparent bool   `json:"transparent"`
}

type Part struct {
	Thought bool   `json:"thought"`
	Text    string `json:"text"`
}

type Event struct {
	Timeout time.Duration `json:"timeout"`
	Name    string        `json:"name"`
}

type Params struct {
	Channel string
	TextBot bool `json:"textBot"`

	Model                    string
	CallId                   string
	Events                   []Event
	StartMessage             string
	Instructions             string                                                 `protobuf:"bytes,9,opt,name=instructions,proto3" json:"instructions,omitempty"`
	Voice                    string                                                 `protobuf:"bytes,10,opt,name=voice,proto3" json:"voice,omitempty"`
	InputAudioTranscription  *ai_bots.OpenAIRequest_Initial_InputAudioTranscription `protobuf:"bytes,11,opt,name=input_audio_transcription,json=inputAudioTranscription,proto3" json:"input_audio_transcription,omitempty"`
	Functions                []byte                                                 `protobuf:"bytes,12,opt,name=functions,proto3" json:"functions,omitempty"`
	TurnDetection            *ai_bots.OpenAIRequest_Initial_TurnDetection           `protobuf:"bytes,13,opt,name=turn_detection,json=turnDetection,proto3" json:"turn_detection,omitempty"`
	ToolChoice               string                                                 `protobuf:"bytes,14,opt,name=tool_choice,json=toolChoice,proto3" json:"tool_choice,omitempty"`
	TranscribeClient         string                                                 `protobuf:"bytes,15,opt,name=transcribe_client,json=transcribeClient,proto3" json:"transcribe_client,omitempty"`
	TranscribeModel          string                                                 `protobuf:"bytes,16,opt,name=transcribe_model,json=transcribeModel,proto3" json:"transcribe_model,omitempty"`
	Temperature              float32                                                `protobuf:"fixed32,17,opt,name=temperature,proto3" json:"temperature,omitempty"`
	MaxResponseOutputTokens  int32                                                  `protobuf:"varint,18,opt,name=max_response_output_tokens,json=maxResponseOutputTokens,proto3" json:"max_response_output_tokens,omitempty"`
	InputAudioNoiseReduction string
	Language                 string
}

func (gp *Params) Valid() error {

	return nil
}

func (gp *Params) String() string {
	return gp.Instructions
}

func ClientConfigFromJson(src []byte) (ClientConfig, error) {
	var cc ClientConfig
	err := json.Unmarshal(src, &cc)
	if err != nil {
		return ClientConfig{}, err
	}
	return cc, nil
}
