package service

import (
	"context"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type EmbeddingStore interface {
	Create(ctx context.Context, domainId, profileId int, embed []*model.Embed) error
	Search(ctx context.Context, domainId, profileId int, q *model.SearchEmbed) ([]*model.Embed, error)
}

type EmbeddingService struct {
	ctx            context.Context
	log            *wlog.Logger
	embeddingStore EmbeddingStore
	cs             *ClientService
}

func NewEmbedding(ctx context.Context, log *wlog.Logger, es EmbeddingStore, cs *ClientService) *EmbeddingService {
	return &EmbeddingService{
		ctx:            ctx,
		log:            log,
		embeddingStore: es,
		cs:             cs,
	}
}

func (s *EmbeddingService) Create(ctx context.Context, domainId, profileId int, typeName string, embed []*model.Embed) error {
	p, err := s.cs.Get(ctx, profileId, domainId)
	if err != nil {
		return err
	}
	contents := make([]string, 0, len(embed))
	for _, e := range embed {
		contents = append(contents, e.Content)
	}

	vec, err := p.EmbedContent(ctx, typeName, contents)
	if err != nil {
		return err
	}
	for i, e := range embed {
		e.Embedding = vec[i]
	}

	return s.embeddingStore.Create(ctx, domainId, profileId, embed)
}

func (s *EmbeddingService) Content(ctx context.Context, domainId, profileId int, q *model.SearchEmbed) (*model.EmbedContext, error) {
	p, err := s.cs.Get(ctx, profileId, domainId)
	if err != nil {
		return nil, err
	}
	vec, err := p.EmbedContent(ctx, q.Type, []string{q.Q})
	if err != nil {
		return nil, err
	}
	if len(vec) == 0 {
		return nil, errors.New("empty embedding")
	}

	q.Embedding = vec[0]

	list, err := s.embeddingStore.Search(ctx, domainId, profileId, q)
	if err != nil {
		return nil, err
	}

	return model.SplitEmbed(list), nil
}
