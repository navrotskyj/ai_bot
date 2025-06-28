package model

import (
	"encoding/json"
	"time"
)

type JsonLog []any

type SessionLog struct {
	Id        int        `json:"id" db:"id"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	StartAt   *time.Time `json:"start_at" db:"start_at"`
	StopAt    *time.Time `json:"stop_at" db:"stop_at"`

	CallId        string  `json:"call_id" db:"call_id"`
	Model         string  `json:"model" db:"model"`
	DialogId      string  `json:"dialog_id" db:"dialog_id"`
	ProfileId     int     `json:"profile_id" db:"profile_id"`
	Transcripts   JsonLog `json:"transcripts" db:"transcripts"`
	Error         JsonLog `json:"error" db:"error"`
	FunctionCalls JsonLog `json:"function_calls" db:"function_calls"`
	FunctionResp  JsonLog `json:"function_resp" db:"function_resp"`
}

func (l *SessionLog) Start() {
	now := time.Now()
	l.StartAt = &now
}

func (l *SessionLog) Stop(err error) {
	now := time.Now()
	l.StopAt = &now
	if err != nil {
		l.Error = append(l.Error, err.Error())
	}
}

func (l *JsonLog) Json() *string {
	if l == nil {
		return nil
	}
	return MarshalString(l)
}

func MarshalString(src any) *string {
	data, _ := json.Marshal(src)
	s := string(data)
	return &s
}
