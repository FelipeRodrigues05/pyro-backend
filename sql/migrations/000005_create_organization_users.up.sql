CREATE TABLE organization_users (
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (organization_id, user_id)
);

-- PK já cobre busca "membros de uma organização" (organization_id primeiro).
-- Esse índice cobre o caminho inverso: "organizações de um usuário".
CREATE INDEX idx_organization_users_user_id ON organization_users (user_id);
