CREATE TABLE licenses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id         UUID NOT NULL REFERENCES plans(id),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    purchased_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT chk_license_owner CHECK (
        (user_id IS NOT NULL AND organization_id IS NULL) OR
        (user_id IS NULL AND organization_id IS NOT NULL)
    )
);

CREATE INDEX idx_licenses_plan_id ON licenses (plan_id);
CREATE INDEX idx_licenses_user_id ON licenses (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_licenses_organization_id ON licenses (organization_id) WHERE organization_id IS NOT NULL;

-- checagem de "licença ativa" é feita o tempo todo (ex: middleware de acesso)
CREATE INDEX idx_licenses_active ON licenses (user_id, organization_id) WHERE deleted_at IS NULL;
