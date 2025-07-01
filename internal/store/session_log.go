package store

import (
	"context"
	"github.com/webitel/ai_bots/infra/sql"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type SessionLogStore struct {
	log *wlog.Logger
	db  sql.Store
}

func NewSessionLogStore(db sql.Store, log *wlog.Logger) *SessionLogStore {
	return &SessionLogStore{
		db:  db,
		log: log,
	}
}

func (s *SessionLogStore) Create(ctx context.Context, log *model.SessionLog) (int, error) {
	var id int
	err := s.db.Get(ctx, &id, `insert into ai_bridge.voice_session_log (created_at, start_at, stop_at, call_id, model, dialog_id, profile_id, transcripts, error, 
		 function_calls, function_resp, input_transcript, output_transcript)
values (@created_at, @start_at, @stop_at, @call_id, @model, @dialog_id, @profile_id, @transcripts, @error, 
        @function_calls, @function_resp, @input_transcript, @output_transcript)
returning id`, map[string]any{
		"created_at":        log.CreatedAt,
		"start_at":          log.StartAt,
		"stop_at":           log.StopAt,
		"call_id":           log.CallId,
		"model":             log.Model,
		"dialog_id":         log.DialogId,
		"profile_id":        log.ProfileId,
		"transcripts":       log.Transcripts.Json(),
		"error":             log.Error.Json(),
		"function_calls":    log.FunctionCalls.Json(),
		"function_resp":     log.FunctionResp.Json(),
		"input_transcript":  log.InputTranscript.Json(),
		"output_transcript": log.OutputTranscript.Json(),
	})

	if err != nil {
		return 0, err
	}

	log.Id = id

	return log.Id, nil
}
