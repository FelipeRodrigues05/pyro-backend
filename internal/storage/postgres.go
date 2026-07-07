package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registra o driver database/sql "pgx" usado por pgxpool
)

type PostgresConfig struct {
	DSN          string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLife  time.Duration
}

func ConnectDB(cfg PostgresConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("storage.ConnectDB: parse config: %w", err)
	}

	poolCfg.MaxConns = int32(cfg.MaxOpenConns) // #nosec G115 -- valor vem de config interna fixa, nunca de input externo
	poolCfg.MinConns = int32(cfg.MaxIdleConns) // #nosec G115 -- idem
	poolCfg.MaxConnLifetime = cfg.ConnMaxLife

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("storage.ConnectDB: new pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("storage.ConnectDB: ping: %w", err)
	}

	return pool, nil
}
