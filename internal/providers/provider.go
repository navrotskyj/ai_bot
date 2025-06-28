package providers

import (
	"context"
	"fmt"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/internal/model"
	"io"
)

type VoiceService interface {
	DebugDir() string
}

type Client interface {
	Id() int
	NewVoiceSession(
		flowConnection string,
		params any,
	) VoiceSession
	Name() string
}

type VoiceSession interface {
	Id() string
	Log() *model.SessionLog
	Voice(
		debugWriter io.Writer,
		stream ai_bots.VoiceBot_ConverseServer,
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
