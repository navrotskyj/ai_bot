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

	Model                   string
	CallId                  string
	Events                  []Event
	StartMessage            string
	Instructions            string
	Voice                   string
	InputAudioTranscription *ai_bots.OpenAIRequest_Initial_InputAudioTranscription
	Functions               []byte
	TurnDetection           *ai_bots.OpenAIRequest_Initial_TurnDetection
	ToolChoice              string
	//TranscribeClient         string // todo
	//TranscribeModel          string // todo
	TranscribeVar            string
	Temperature              float32
	MaxResponseOutputTokens  int32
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
