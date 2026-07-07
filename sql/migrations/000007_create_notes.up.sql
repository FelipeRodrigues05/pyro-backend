CREATE TABLE notes (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title        VARCHAR(255) NOT NULL,
    content      TEXT,
    tags         TEXT[],
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at   TIMESTAMPTZ,

    -- coluna gerada de busca full-text em português: título pesa mais (A)
    -- que o conteúdo (B) no ranking de relevância (ts_rank)
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('portuguese', coalesce(title, '')), 'A') ||
        setweight(to_tsvector('portuguese', coalesce(content, '')), 'B')
    ) STORED
);

-- toda listagem de notas é sempre "dentro de um workspace" (multi-tenancy)
CREATE INDEX idx_notes_workspace_id ON notes (workspace_id) WHERE deleted_at IS NULL;

-- índice GIN é o que faz a busca full-text (to_tsquery/websearch_to_tsquery) ser rápida
CREATE INDEX idx_notes_search_vector ON notes USING GIN (search_vector);

-- busca/filtro por tags (ex: WHERE tags @> ARRAY['go'])
CREATE INDEX idx_notes_tags ON notes USING GIN (tags);

-- ordenação padrão de listagem (mais recentes primeiro) por workspace
CREATE INDEX idx_notes_workspace_created_at ON notes (workspace_id, created_at DESC) WHERE deleted_at IS NULL;
