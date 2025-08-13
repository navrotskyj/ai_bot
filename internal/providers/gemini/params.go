package gemini

import (
	"cloud.google.com/go/auth"
	"encoding/json"
	"errors"
	"fmt"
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

type Config struct {
	*genai.ClientConfig
	JSON json.RawMessage `json:"json"`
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

func ClientConfigFromJson(src []byte) (*Config, error) {
	var cc Config
	err := json.Unmarshal(src, &cc)
	if err != nil {
		return nil, err
	}

	if cc.Backend == genai.BackendVertexAI {
		var sa struct {
			ClientEmail string `json:"client_email"`
			PrivateKey  string `json:"private_key"`
			TokenURI    string `json:"token_uri"`
			ProjectID   string `json:"project_id"`
		}
		if err = json.Unmarshal([]byte(cc.JSON), &sa); err != nil {
			return nil, fmt.Errorf("invalid service-account JSON: %w", err)
		}
		var tp auth.TokenProvider
		tp, err = auth.New2LOTokenProvider(&auth.Options2LO{
			Email:      sa.ClientEmail,
			PrivateKey: []byte(sa.PrivateKey),
			TokenURL:   sa.TokenURI,
			Scopes:     []string{"https://www.googleapis.com/auth/cloud-platform"},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create 2LO token provider: %w", err)
		}
		cc.Credentials = auth.NewCredentials(&auth.CredentialsOptions{
			TokenProvider: tp,
			JSON:          cc.JSON,
		})
		cc.APIKey = ""
		cc.Project = sa.ProjectID

	}

	return &cc, nil
}
