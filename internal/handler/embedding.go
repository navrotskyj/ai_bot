package handler

import (
	"context"
	"github.com/webitel/ai_bots/gen/ai_bots"
	"github.com/webitel/ai_bots/infra/grpc"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type EmbeddingService interface {
	Create(ctx context.Context, domainId, profileId int, typeName string, embed []*model.Embed) error
	Content(ctx context.Context, domainId, profileId int, q *model.SearchEmbed) (*model.EmbedContext, error)
}

type Embedding struct {
	log *wlog.Logger
	svc EmbeddingService
	ai_bots.UnsafeEmbeddingServiceServer
}

func NewEmbedding(svc EmbeddingService, s *grpc.Server, l *wlog.Logger) *Embedding {

	embed := &Embedding{
		svc: svc,
		log: l,
	}
	ai_bots.RegisterEmbeddingServiceServer(s, embed)

	return embed
}

func (e *Embedding) CreateEmbedding(ctx context.Context, req *ai_bots.CreateEmbeddingRequest) (*ai_bots.CreateEmbeddingResponse, error) {
	embed := make([]*model.Embed, 0, len(req.Embed))
	for _, v := range req.Embed {
		embed = append(embed, &model.Embed{
			Content:   v.Content,
			Embedding: v.Embedding,
			Metadata:  v.Metadata,
		})
	}

	err := e.svc.Create(ctx, int(req.DomainId), int(req.ProfileId), req.Type, embed)
	if err != nil {
		return nil, err
	}

	return &ai_bots.CreateEmbeddingResponse{}, nil
}

func (e *Embedding) GetContent(ctx context.Context, req *ai_bots.GetContentRequest) (*ai_bots.GetContentResponse, error) {
	s := model.SearchEmbed{
		Q:         req.Query,
		Threshold: req.Threshold,
		Embedding: nil,
		Limit:     int(req.Limit),
	}

	embedCtx, err := e.svc.Content(ctx, int(req.DomainId), int(req.ProfileId), &s)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(embedCtx.Ids))
	for _, v := range embedCtx.Ids {
		ids = append(ids, int64(v))
	}

	return &ai_bots.GetContentResponse{
		Content:  embedCtx.Content,
		Distance: embedCtx.Distance,
		Ids:      ids,
		Metadata: nil,
	}, nil
}
