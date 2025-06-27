package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/wlog"
	"golang.org/x/sync/singleflight"
)

type ProviderCredentialsStore interface {
	Get(ctx context.Context, id int, domainId int) (*model.ProviderCredentials, error)
}

type ClientStore interface {
	Get(id int) (model.Client, error)
	Add(id int, client model.Client) error
}

type ClientService struct {
	ctx           context.Context
	log           *wlog.Logger
	clientsStore  ClientStore
	providerStore ProviderCredentialsStore
	sg            singleflight.Group
}

func NewClient(ctx context.Context, log *wlog.Logger, cs ClientStore, ps ProviderCredentialsStore) *ClientService {
	return &ClientService{
		ctx:           ctx,
		log:           log,
		clientsStore:  cs,
		providerStore: ps,
	}
}

func (s *ClientService) Get(ctx context.Context, profileId int, domainId int) (model.Client, error) {
	cli, _ := s.clientsStore.Get(profileId)
	if cli != nil {
		return cli, nil
	}

	c, err, shared := s.sg.Do(fmt.Sprintf("%d-%d", profileId, domainId), func() (any, error) {
		pc, err := s.providerStore.Get(ctx, profileId, domainId)
		if err != nil {
			return nil, err
		}

		switch pc.ProviderName {
		case gemini.Name:
			cli, err = gemini.NewClient(s.ctx, *pc)
		default:
			return nil, errors.New("invalid provider")
		}

		if err != nil {
			return nil, err
		}

		return cli, nil

	})

	if err != nil {
		return nil, err
	}

	cli = c.(model.Client)

	if !shared {
		_ = s.clientsStore.Add(profileId, cli)
	}

	return cli, nil
}
