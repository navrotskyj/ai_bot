package model

import (
	"fmt"
	"github.com/pgvector/pgvector-go"
)

type Vector []float32

func (v *Vector) Scan(src any) (err error) {
	vec := pgvector.Vector{}

	switch src := src.(type) {
	case []byte:
		return vec.Parse(string(src))
	case pgvector.Vector:
		*v = src.Slice()
		return nil

	case string:
		return vec.Parse(src)
	default:
		return fmt.Errorf("unsupported data type: %T", src)
	}
}
