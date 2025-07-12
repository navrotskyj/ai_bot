package providers

import (
	"context"
	"fmt"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/internal/model"
	"io"
)

//go:generate mockery --name ConverseStream --output mocks --outpkg mocks --case underscore
type ConverseStream interface {
	Send(request *ai_bots.ConverseResponse) error
	Recv() (*ai_bots.ConverseRequest, error)
	Context() context.Context
}

type Client interface {
	Id() int
	NewSession(
		callId string,
		flowConnection string,
		params any,
	) Session
	Name() string
	EmbedContent(ctx context.Context, typeName string, text []string) ([][]float32, error)
}

type Session interface {
	Id() string
	Log() *model.SessionLog
	Converse(
		debugWriter io.Writer,
		stream ConverseStream,
	) error
}

// Provider defines a common interface for all providers.
type Provider interface {
	Name() string
	NewClient(ctx context.Context, provider model.ProviderCredentials) (Client, error)
}

type ProviderManager struct {
	providers map[string]Provider
}

// NewProviderManager приймає список провайдерів і реєструє їх у мапі.
func NewProviderManager(providersList []Provider) *ProviderManager {
	manager := &ProviderManager{
		providers: make(map[string]Provider),
	}
	for _, p := range providersList {
		manager.providers[p.Name()] = p
	}
	return manager
}

func (m *ProviderManager) Get(name string) (Provider, error) {
	provider, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", name)
	}
	return provider, nil
}
