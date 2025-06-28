package service

import (
	"context"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type SessionLogStore interface {
	Create(ctx context.Context, log *model.SessionLog) (int, error)
}

type SessionLogService struct {
	ctx             context.Context
	log             *wlog.Logger
	sessionLogStore SessionLogStore
}

func NewSessionLog(ctx context.Context, log *wlog.Logger, sl SessionLogStore) *SessionLogService {
	return &SessionLogService{
		ctx:             ctx,
		log:             log,
		sessionLogStore: sl,
	}
}

func (s *SessionLogService) Create(ctx context.Context, log *model.SessionLog) error {
	_, err := s.sessionLogStore.Create(ctx, log)
	return err
}
