package service

import (
	"context"

	"fmt"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"golang.org/x/sync/singleflight"
)

type ProviderCredentialsStore interface {
	Get(ctx context.Context, id int, domainId int) (*model.ProviderCredentials, error)
}

type ClientStore interface {
	Get(id int) (providers.Client, error)
	Add(id int, client providers.Client) error
}

type ClientService struct {
	ctx           context.Context
	log           *wlog.Logger
	clientsStore  ClientStore
	providerStore ProviderCredentialsStore
	pm            *providers.ProviderManager
	sg            singleflight.Group
}

func NewClient(ctx context.Context, log *wlog.Logger, cs ClientStore, pm *providers.ProviderManager, ps ProviderCredentialsStore) *ClientService {
	return &ClientService{
		ctx:           ctx,
		log:           log,
		clientsStore:  cs,
		providerStore: ps,
		pm:            pm,
	}
}

func (s *ClientService) Provider(name string) (providers.Provider, error) {
	return s.pm.Get(name)
}

func (s *ClientService) Get(ctx context.Context, profileId int, domainId int) (providers.Client, error) {
	cli, _ := s.clientsStore.Get(profileId)
	if cli != nil {
		return cli, nil
	}

	c, err, shared := s.sg.Do(fmt.Sprintf("%d-%d", profileId, domainId), func() (any, error) {
		var err error
		var pc *model.ProviderCredentials
		var pr providers.Provider

		pc, err = s.providerStore.Get(ctx, profileId, domainId)
		if err != nil {
			return nil, err
		}

		pr, err = s.pm.Get(pc.ProviderName)
		if err != nil {
			return nil, err
		}

		return pr.NewClient(s.ctx, *pc)
	})

	if err != nil {
		return nil, err
	}

	cli = c.(providers.Client)

	if !shared {
		_ = s.clientsStore.Add(profileId, cli)
	}

	return cli, nil
}
