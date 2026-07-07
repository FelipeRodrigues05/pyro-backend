CREATE TABLE workspaces (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES organizations(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ,

    CONSTRAINT chk_workspace_owner CHECK (
        (user_id IS NOT NULL AND organization_id IS NULL) OR
        (user_id IS NULL AND organization_id IS NOT NULL)
    )
);

-- toda query de notas/workspace já filtra por dono (multi-tenancy),
-- então esses índices são usados o tempo todo, não só em joins ocasionais
CREATE INDEX idx_workspaces_user_id ON workspaces (user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_workspaces_organization_id ON workspaces (organization_id) WHERE organization_id IS NOT NULL;
