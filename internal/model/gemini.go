package model

import (
	"github.com/pkg/errors"
)

type GeminiConnection interface {
	Id() string
}

type GeminiSessionResumption struct {
	Handle      string `json:"handle"`
	Transparent bool   `json:"transparent"`
}

type GeminiPart struct {
	Thought bool   `json:"thought"`
	Text    string `json:"text"`
}

type SystemcInstruction struct {
	Parts []GeminiPart `json:"parts"`
	Role  string       `json:"role"`
}

type GeminiParams struct {
	SystemcInstruction SystemcInstruction       `json:"systemcInstruction"`
	VoiceName          string                   `json:"voiceName"`
	MediaResolution    string                   `json:"mediaResolution"`
	Temperature        float32                  `json:"temperature"`
	Language           string                   `json:"language"`
	TranscribeModel    string                   `json:"transcribeModel"`
	TranscribeClient   string                   `json:"transcribeClient"`
	Model              string                   `json:"model"`
	SessionResumption  *GeminiSessionResumption `json:"sessionResumption"`
	StartMessage       string                   `json:"startMessage"`
}

func (gp *GeminiParams) Valid() error {
	if len(gp.SystemcInstruction.Parts) == 0 {
		return errors.New("no parts specified")
	}

	return nil
}

func (gp *GeminiParams) String() string {
	s := ""
	for i, part := range gp.SystemcInstruction.Parts {
		if i > 0 {
			s += ". "
		}
		s += part.Text
	}
	return s
}
