package postgres

import "time"

type Option func(*Postgres)

func MaxAttempts(attempts int) Option {
	return func(p *Postgres) {
		p.maxAttempts = attempts
	}
}

func MaxOpen(maxOpen int) Option {
	return func(p *Postgres) {
		p.maxOpen = maxOpen
	}
}

func MaxIdle(maxIdle int) Option {
	return func(p *Postgres) {
		p.maxIdle = maxIdle
	}
}

func MaxPool(maxPool int) Option {
	return func(p *Postgres) {
		p.maxPool = maxPool
	}
}

func MaxTimeout(maxTimeout int) Option {
	return func(p *Postgres) {
		p.maxTimeout = time.Duration(maxTimeout)
	}
}
