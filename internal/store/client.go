package store

import (
	"github.com/hashicorp/golang-lru/v2/expirable"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
	"time"
)

const (
	cacheClientsSize = 1000
	cacheExpire      = 1 * time.Minute
)

var ErrClientNotFound = errors.New("client not found in cache")

type ClientStore struct {
	log     *wlog.Logger
	clients *expirable.LRU[int, providers.Client]
}

func NewClientStore(log *wlog.Logger) *ClientStore {
	clients := expirable.NewLRU[int, providers.Client](cacheClientsSize, nil, cacheExpire)

	return &ClientStore{
		log:     log,
		clients: clients,
	}
}

func (s *ClientStore) Get(id int) (providers.Client, error) {
	cli, ok := s.clients.Get(id)
	if ok {
		s.log.Debug("client cache hit", wlog.Int("client_id", id))
		return cli, nil
	}
	s.log.Debug("client cache miss", wlog.Int("client_id", id))
	return nil, ErrClientNotFound
}

func (s *ClientStore) Add(id int, client providers.Client) error {
	s.log.Debug("adding new client to cache", wlog.Int("client_id", id))
	s.clients.Add(id, client)
	return nil
}
