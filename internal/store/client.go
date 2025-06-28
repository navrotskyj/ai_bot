package store

import (
	"github.com/hashicorp/golang-lru/v2/simplelru"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/wlog"
)

const (
	cacheClientsSize = 1000
)

type ClientStore struct {
	log     *wlog.Logger
	clients *simplelru.LRU[int, providers.Client]
}

func NewClientStore(log *wlog.Logger) *ClientStore {
	clients, err := simplelru.NewLRU[int, providers.Client](cacheClientsSize, nil)
	if err != nil {
		panic(err.Error()) // cacheSize == 0
	}

	return &ClientStore{
		log:     log,
		clients: clients,
	}
}

func (s *ClientStore) Get(id int) (providers.Client, error) {
	cli, ok := s.clients.Get(id)
	if ok {
		return cli, nil
	}

	return nil, errors.New("client not found")
}

func (s *ClientStore) Add(id int, client providers.Client) error {
	s.clients.Add(id, client)
	return nil
}
