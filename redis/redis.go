package redis

import (
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	_defaultDialTimeout      = 5 * time.Second
	_defaultPoolTimeout      = 5 * time.Second
	_defaultReadTimeout      = 5 * time.Second
	_defaultWriteTimeout     = 5 * time.Second
	_defaultPoolSize     int = 5
	_defaultMaxIdleConns int = 1
)

type Redis struct {
	Options *redis.Options
	Conn    *redis.Client
}

func New(host, pass string, db int, opts ...Option) (*Redis, error) {
	redisOptions := redis.Options{
		Addr:         host,
		Password:     pass,
		DB:           db,
		DialTimeout:  _defaultDialTimeout,
		PoolTimeout:  _defaultPoolTimeout,
		ReadTimeout:  _defaultReadTimeout,
		WriteTimeout: _defaultWriteTimeout,
		PoolSize:     _defaultPoolSize,
		MaxIdleConns: _defaultMaxIdleConns,
	}

	for _, opt := range opts {
		opt(&redisOptions)
	}

	rdb := redis.NewClient(&redisOptions)

	return &Redis{
		Options: &redisOptions,
		Conn:    rdb,
	}, nil
}
