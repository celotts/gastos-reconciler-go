CREATE TABLE documents (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  batch_id UUID NOT NULL REFERENCES batches(id),
  kind TEXT NOT NULL CHECK (kind IN ('cfdi','ticket','factura','manual')),
  status TEXT NOT NULL CHECK (status IN ('validado','requiere_revision','duplicado','conciliado','pendiente')),
  issuer_rfc TEXT NOT NULL DEFAULT '', issuer_name TEXT NOT NULL DEFAULT '',
  receiver_rfc TEXT NOT NULL DEFAULT '', folio TEXT NOT NULL DEFAULT '',
  cfdi_uuid TEXT NOT NULL DEFAULT '', issued_at DATE,
  subtotal_cents BIGINT NOT NULL DEFAULT 0, tax_cents BIGINT NOT NULL DEFAULT 0,
  discount_cents BIGINT NOT NULL DEFAULT 0, total_cents BIGINT NOT NULL DEFAULT 0,
  currency TEXT NOT NULL DEFAULT 'MXN', category TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '', file_name TEXT NOT NULL DEFAULT '',
  mime TEXT NOT NULL DEFAULT '', size_bytes BIGINT NOT NULL DEFAULT 0,
  sha256 TEXT NOT NULL DEFAULT '', storage_path TEXT NOT NULL DEFAULT '',
  extraction_status TEXT NOT NULL DEFAULT 'no_aplica', review_reason TEXT NOT NULL DEFAULT '',
  duplicate_of UUID REFERENCES documents(id), created_by UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_documents_tenant_batch ON documents(tenant_id, batch_id, status);
CREATE UNIQUE INDEX idx_documents_sha ON documents(tenant_id, sha256) WHERE sha256 <> '';
CREATE TABLE bank_transactions (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  batch_id UUID NOT NULL REFERENCES batches(id), txn_date DATE NOT NULL,
  description TEXT NOT NULL DEFAULT '', reference TEXT NOT NULL DEFAULT '',
  amount_cents BIGINT NOT NULL, balance_cents BIGINT,
  status TEXT NOT NULL DEFAULT 'sin_conciliar' CHECK (status IN ('sin_conciliar','conciliado','ignorado')),
  row_hash TEXT NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_txn_tenant_batch ON bank_transactions(tenant_id, batch_id, status);
CREATE UNIQUE INDEX idx_txn_row_hash ON bank_transactions(tenant_id, batch_id, row_hash) WHERE row_hash <> '';
CREATE TABLE matches (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  batch_id UUID NOT NULL REFERENCES batches(id),
  document_id UUID NOT NULL UNIQUE REFERENCES documents(id),
  bank_transaction_id UUID NOT NULL REFERENCES bank_transactions(id),
  kind TEXT NOT NULL DEFAULT 'manual', score INT NOT NULL DEFAULT 100,
  explanation TEXT NOT NULL DEFAULT '', created_by UUID,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_matches_tenant_batch ON matches(tenant_id, batch_id);
CREATE INDEX idx_matches_txn ON matches(bank_transaction_id);
