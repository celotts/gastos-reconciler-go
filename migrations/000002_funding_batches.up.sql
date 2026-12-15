CREATE TABLE funding_sources (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  name TEXT NOT NULL, type TEXT NOT NULL CHECK (type IN ('banco','caja_chica','tarjeta')),
  bank TEXT NOT NULL DEFAULT '', last4 TEXT NOT NULL DEFAULT '',
  currency TEXT NOT NULL DEFAULT 'MXN', opening_balance_cents BIGINT NOT NULL DEFAULT 0,
  active BOOLEAN NOT NULL DEFAULT true, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_funding_tenant ON funding_sources(tenant_id);
CREATE TABLE batches (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  funding_source_id UUID NOT NULL REFERENCES funding_sources(id),
  folio TEXT NOT NULL, period_year INT NOT NULL, period_month INT NOT NULL CHECK (period_month BETWEEN 1 AND 12),
  status TEXT NOT NULL DEFAULT 'abierto' CHECK (status IN ('abierto','en_revision','cerrado')),
  expected_total_cents BIGINT NOT NULL DEFAULT 0,
  parent_batch_id UUID REFERENCES batches(id), is_complementary BOOLEAN NOT NULL DEFAULT false,
  close_reason TEXT NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, folio)
);
CREATE INDEX idx_batches_tenant ON batches(tenant_id, period_year, period_month);
