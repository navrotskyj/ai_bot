package model

import "encoding/json"

type ProviderCredentials struct {
	Id           int             `json:"id" db:"id"`
	Name         string          `json:"name" db:"name"`
	DomainId     int             `json:"domain_id" db:"domain_id"`
	Description  *string         `json:"description" db:"description"`
	ProviderName string          `json:"provider_name" db:"provider_name"`
	Credentials  json.RawMessage `json:"credentials" db:"credentials"`
}
