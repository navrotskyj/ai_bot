package gemini

import (
	"encoding/json"
	"errors"
	"google.golang.org/genai"
	"time"
)

const (
	Name = "gemini"
)

type SessionResumption struct {
	Handle      string `json:"handle"`
	Transparent bool   `json:"transparent"`
}

type Part struct {
	Thought bool   `json:"thought"`
	Text    string `json:"text"`
}

type SystemcInstruction struct {
	Parts []Part `json:"parts"`
	Role  string `json:"role"`
}

type Event struct {
	Timeout time.Duration `json:"timeout"`
	Name    string        `json:"name"`
}

type VAD struct {
	StartOfSpeechSensitivity string
	EndOfSpeechSensitivity   string
	PrefixPaddingMs          *int32
	SilenceDurationMs        *int32
}

type Params struct {
	Channel            string
	TextBot            bool               `json:"textBot"`
	SystemcInstruction SystemcInstruction `json:"systemcInstruction"`
	VoiceName          string             `json:"voiceName"`
	MediaResolution    string             `json:"mediaResolution"`
	Temperature        float32            `json:"temperature"`
	Language           string             `json:"language"`
	//TranscribeModel    string             `json:"transcribeModel"`
	//TranscribeClient   string             `json:"transcribeClient"`
	TranscribeVar     string
	Model             string             `json:"model"`
	SessionResumption *SessionResumption `json:"sessionResumption"`
	StartMessage      string             `json:"startMessage"`
	Events            []Event            `json:"events"`
	Tools             json.RawMessage    `json:"tools"`
	VAD               *VAD               `json:"VAD"`
}

func (gp *Params) Valid() error {
	if len(gp.SystemcInstruction.Parts) == 0 {
		return errors.New("no parts specified")
	}

	return nil
}

func (gp *Params) String() string {
	s := ""
	for i, part := range gp.SystemcInstruction.Parts {
		if i > 0 {
			s += ". "
		}
		s += part.Text
	}
	return s
}

func ClientConfigFromJson(src []byte) (*genai.ClientConfig, error) {
	var cc genai.ClientConfig
	err := json.Unmarshal(src, &cc)
	if err != nil {
		return nil, err
	}
	return &cc, nil
}
