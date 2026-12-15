package reconciliation

import "time"

type Document struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	BatchID          string    `json:"batch_id"`
	Kind             string    `json:"kind"`
	Status           string    `json:"status"`
	IssuerRFC        string    `json:"issuer_rfc"`
	IssuerName       string    `json:"issuer_name"`
	ReceiverRFC      string    `json:"receiver_rfc"`
	Folio            string    `json:"folio"`
	UUID             string    `json:"uuid"`
	IssuedAt         *string   `json:"issued_at"`
	SubtotalCents    int64     `json:"subtotal_cents"`
	TaxCents         int64     `json:"tax_cents"`
	DiscountCents    int64     `json:"discount_cents"`
	TotalCents       int64     `json:"total_cents"`
	Currency         string    `json:"currency"`
	Category         string    `json:"category"`
	Description      string    `json:"description"`
	FileName         string    `json:"file_name"`
	Mime             string    `json:"mime"`
	SizeBytes        int64     `json:"size_bytes"`
	SHA256           string    `json:"sha256"`
	HasOriginal      bool      `json:"has_original"`
	StoragePath      string    `json:"-"`
	ExtractionStatus string    `json:"extraction_status"`
	ReviewReason     string    `json:"review_reason"`
	DuplicateOf      *string   `json:"duplicate_of"`
	CreatedAt        time.Time `json:"created_at"`
}

func ValidKind(k string) bool {
	return k == "cfdi" || k == "ticket" || k == "factura" || k == "manual"
}
