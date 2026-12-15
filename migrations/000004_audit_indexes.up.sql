CREATE TABLE audit_logs (
  id UUID PRIMARY KEY, tenant_id UUID NOT NULL REFERENCES tenants(id),
  actor_id UUID, actor_name TEXT NOT NULL DEFAULT '', action TEXT NOT NULL,
  summary TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_tenant ON audit_logs(tenant_id, created_at DESC);
CREATE INDEX idx_documents_content ON documents(tenant_id, issuer_rfc, total_cents, issued_at);
