package model

import (
	"encoding/json"
)

type SearchEmbed struct {
	Q         string
	Threshold float32
	Embedding []float32
}

type Embed struct {
	Id        int64           `json:"id" db:"id"`
	ProfileId int             `json:"profile_id" db:"profile_id"`
	Content   string          `json:"content" db:"content"`
	Embedding Vector          `json:"embedding" db:"embedding"`
	Metadata  json.RawMessage `json:"metadata" db:"metadata"`
}
