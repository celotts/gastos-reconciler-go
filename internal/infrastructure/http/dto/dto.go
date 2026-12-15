package dto

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Device   string `json:"device"`
}
type RegisterRequest struct {
	CompanyName string `json:"company_name"`
	RFC         string `json:"rfc"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
type FundingRequest struct {
	Name                string `json:"name"`
	Type                string `json:"type"`
	Bank                string `json:"bank"`
	Last4               string `json:"last4"`
	Currency            string `json:"currency"`
	OpeningBalanceCents int64  `json:"opening_balance_cents"`
	Active              *bool  `json:"active"`
}
type BatchRequest struct {
	FundingSourceID    string `json:"funding_source_id"`
	PeriodYear         int    `json:"period_year"`
	PeriodMonth        int    `json:"period_month"`
	ExpectedTotalCents int64  `json:"expected_total_cents"`
}
type CloseRequest struct {
	Reason   string `json:"reason"`
	Override bool   `json:"override"`
}
type ReasonRequest struct {
	Reason string `json:"reason"`
}
type DocumentRequest struct {
	BatchID       string  `json:"batch_id"`
	Kind          string  `json:"kind"`
	IssuerRFC     string  `json:"issuer_rfc"`
	IssuerName    string  `json:"issuer_name"`
	ReceiverRFC   string  `json:"receiver_rfc"`
	Folio         string  `json:"folio"`
	UUID          string  `json:"uuid"`
	IssuedAt      *string `json:"issued_at"`
	SubtotalCents int64   `json:"subtotal_cents"`
	TaxCents      int64   `json:"tax_cents"`
	DiscountCents int64   `json:"discount_cents"`
	TotalCents    int64   `json:"total_cents"`
	Currency      string  `json:"currency"`
	Category      string  `json:"category"`
	Description   string  `json:"description"`
}
type TransactionRequest struct {
	BatchID      string `json:"batch_id"`
	TxnDate      string `json:"txn_date"`
	Description  string `json:"description"`
	Reference    string `json:"reference"`
	AmountCents  int64  `json:"amount_cents"`
	BalanceCents *int64 `json:"balance_cents"`
}
type TransactionStatusRequest struct {
	Status string `json:"status"`
}
type MatchRequest struct {
	DocumentIDs       []string `json:"document_ids"`
	BankTransactionID string   `json:"bank_transaction_id"`
}
type AutoMatchRequest struct {
	BatchID        string `json:"batch_id"`
	ToleranceCents *int64 `json:"tolerance_cents"`
	ToleranceDays  *int   `json:"tolerance_days"`
}
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}
