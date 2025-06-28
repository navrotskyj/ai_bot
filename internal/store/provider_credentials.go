package store

import (
	"context"
	"encoding/json"
	"github.com/webitel/ai_bots/infra/encrypter"
	"github.com/webitel/ai_bots/infra/sql"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type ProviderCredentials struct {
	db            sql.Store
	log           *wlog.Logger
	dataEncrypter *encrypter.DataEncrypter
}

func NewProviderCredentialsStore(db sql.Store, de *encrypter.DataEncrypter, log *wlog.Logger) *ProviderCredentials {
	return &ProviderCredentials{
		db:            db,
		log:           log,
		dataEncrypter: de,
	}
}

func (s *ProviderCredentials) SetCredentials(id, domainId int, credentials json.RawMessage) error {
	cred, err := s.dataEncrypter.Encrypt(credentials)
	if err != nil {
		return err
	}

	return s.db.Exec(context.Background(), `UPDATE ai_bridge.provider_credentials 
    SET credentials = @credentials
where id = @id and domain_id = @domain_id`, map[string]any{
		"id":          id,
		"domain_id":   domainId,
		"credentials": cred,
	})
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
where id = @id and domain_id = @domain_id`, map[string]any{
		"id":        id,
		"domain_id": domainId,
	})

	if err != nil {
		return nil, err
	}

	res.Credentials, err = s.dataEncrypter.Decrypt(res.Credentials)
	if err != nil {
		return nil, err
	}

	return &res, nil
}
