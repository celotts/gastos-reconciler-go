package reconciliation

import "time"

type FundingSource struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	Name                string    `json:"name"`
	Type                string    `json:"type"`
	Bank                string    `json:"bank"`
	Last4               string    `json:"last4"`
	Currency            string    `json:"currency"`
	OpeningBalanceCents int64     `json:"opening_balance_cents"`
	Active              bool      `json:"active"`
	CreatedAt           time.Time `json:"created_at"`
}

func ValidFundingType(t string) bool { return t == "banco" || t == "caja_chica" || t == "tarjeta" }
