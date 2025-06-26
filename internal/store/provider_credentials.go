package store

import (
	"context"
	"github.com/webitel/ai_bots/infra/sql"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type ProviderCredentials struct {
	db  sql.Store
	log *wlog.Logger
}

func NewProviderCredentialsStore(db sql.Store, log *wlog.Logger) *ProviderCredentials {
	return &ProviderCredentials{
		db:  db,
		log: log,
	}
}

func (s *ProviderCredentials) Get(ctx context.Context, id int, domainId int) (*model.ProviderCredentials, error) {
	var res model.ProviderCredentials
	err := s.db.Get(ctx, &res, `select 
    id,
    name,
    domain_id,
    description,
    provider_name,
    credentials
from ai_bridge.provider_credentials
where id = $1 and domain_id = $2`, id, domainId)

	if err != nil {
		return nil, err
	}

	return &res, nil
}
