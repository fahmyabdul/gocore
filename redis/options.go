package redis

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type Option func(*redis.Options)

func DialTimeout(timeout int) Option {
	return func(r *redis.Options) {
		if timeout == 0 {
			return
		}
		r.DialTimeout = time.Duration(timeout) * time.Second
	}
}

func PoolTimeout(timeout int) Option {
	return func(r *redis.Options) {
		if timeout == 0 {
			return
		}
		r.PoolTimeout = time.Duration(timeout) * time.Second
	}
}

func ReadTimeout(timeout int) Option {
	return func(r *redis.Options) {
		if timeout == 0 {
			return
		}
		r.ReadTimeout = time.Duration(timeout) * time.Second
	}
}

func WriteTimeout(timeout int) Option {
	return func(r *redis.Options) {
		r.WriteTimeout = time.Duration(timeout) * time.Second
	}
}

func PoolSize(size int) Option {
	return func(r *redis.Options) {
		if size == 0 {
			return
		}
		r.PoolSize = size
	}
}

func MaxIdleConns(max int) Option {
	return func(r *redis.Options) {
		r.MaxIdleConns = max
	}
}
