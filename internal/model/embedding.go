package model

import (
	"encoding/json"
)

type SearchEmbed struct {
	Q         string
	Type      string
	Threshold float32
	Embedding []float32
	Limit     int
}

type Embed struct {
	Id        int             `json:"id" db:"id"`
	ProfileId int             `json:"profile_id" db:"profile_id"`
	Content   string          `json:"content" db:"content"`
	Embedding Vector          `json:"embedding" db:"embedding"`
	Metadata  json.RawMessage `json:"metadata" db:"metadata"`
	Distance  *float32        `json:"distance" db:"distance"`
}

type EmbedContext struct {
	Content  string
	Distance float32
	Metadata json.RawMessage
	Ids      []int
}

func SplitEmbed(e []*Embed) *EmbedContext {
	c := &EmbedContext{}
	k := 0

	for _, v := range e {
		c.Content += v.Content + "\n"
		c.Ids = append(c.Ids, v.Id)
		if v.Distance != nil {
			c.Distance += *v.Distance
			k++
		}
	}
	c.Distance /= float32(k)

	return c
}
