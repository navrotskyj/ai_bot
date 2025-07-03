package store

import (
	"context"
	"github.com/pgvector/pgvector-go"
	"github.com/pkg/errors"
	"github.com/webitel/ai_bots/infra/sql"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type EmbeddingStore struct {
	log *wlog.Logger
	db  sql.Store
}

type EmbeddingSource struct {
	embed     []*model.Embed
	idx       int
	domainId  int
	profileId int
}

func (e *EmbeddingSource) Next() bool {
	e.idx++
	return e.idx <= len(e.embed)
}

func (e *EmbeddingSource) Values() ([]interface{}, error) {
	embed := e.embed[e.idx-1]
	return []interface{}{e.domainId, e.profileId, pgvector.NewVector(embed.Embedding), embed.Content, embed.Metadata}, nil
}

func (e *EmbeddingSource) Err() error {
	return nil
}

func NewEmbeddingStore(db sql.Store, log *wlog.Logger) *EmbeddingStore {
	return &EmbeddingStore{
		db:  db,
		log: log,
	}
}

func (s *EmbeddingStore) Create(ctx context.Context, domainId, profileId int, embed []*model.Embed) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	source := &EmbeddingSource{
		embed:     embed,
		idx:       0,
		domainId:  domainId,
		profileId: profileId,
	}

	cnt, err := tx.CopyFrom(ctx, []string{"ai_bridge", "documents"},
		[]string{"domain_id", "profile_id", "embedding", "content", "metadata"}, source)
	if err != nil {
		goto _error
	}

	if cnt != int64(len(embed)) {
		err = errors.New("incorrect number of embeddings")
		goto _error
	}
	err = tx.Commit(ctx)

_error:
	tx.Rollback(ctx)

	return err
}

func (s *EmbeddingStore) Search(ctx context.Context, domainId, profileId int, q *model.SearchEmbed) ([]*model.Embed, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 1
	}

	var embed []*model.Embed
	err := s.db.Select(ctx, &embed, `SELECT
    id,
    profile_id,
    embedding,
    content,
    metadata,
    embedding <=> @vec as "distance"
FROM
    ai_bridge.documents
WHERE domain_id = @domain_id
    and profile_id = @profile_id
	and (embedding <=> @vec) < @threshold 
ORDER BY
    embedding <=> @vec 
LIMIT @limit`, map[string]any{
		"domain_id":  domainId,
		"profile_id": profileId,
		"threshold":  q.Threshold,
		"vec":        pgvector.NewVector(q.Embedding),
		"limit":      limit,
	})

	if err != nil {
		return nil, err
	}

	return embed, nil
}
