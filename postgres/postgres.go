package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	_defaultMaxAttempts = 5
	_defaultMaxOpen     = 5
	_defaultMaxIdle     = 10
	_defaultMaxPool     = 1
	_defaultMaxTimeout  = 10 * time.Second
)

type Postgres struct {
	maxAttempts int
	maxOpen     int
	maxIdle     int
	maxPool     int
	maxTimeout  time.Duration

	Pool *pgxpool.Pool
}

func New(url string, opts ...Option) (*Postgres, error) {
	pg := Postgres{
		maxAttempts: _defaultMaxAttempts,
		maxOpen:     _defaultMaxOpen,
		maxIdle:     _defaultMaxIdle,
		maxPool:     _defaultMaxPool,
		maxTimeout:  _defaultMaxTimeout,
	}

	for _, opt := range opts {
		opt(&pg)
	}

	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = int32(pg.maxPool)

	for pg.maxAttempts > 0 {
		pg.Pool, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err == nil {
			break
		}

		time.Sleep(pg.maxTimeout)

		pg.maxAttempts--
	}

	if pg.Pool == nil {
		return nil, fmt.Errorf("database unreachable")
	}

	return &pg, nil
}

func (p *Postgres) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}
