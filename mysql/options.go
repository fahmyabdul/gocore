package mysql

import "time"

type Option func(*Mysql)

// MaxAttempts -.
func MaxAttempts(attempts int) Option {
	return func(c *Mysql) {
		c.maxAttempts = attempts
	}
}

// MaxOpen -.
func MaxOpen(size int) Option {
	return func(c *Mysql) {
		c.maxOpen = size
	}
}

// MaxIdle -.
func MaxIdle(size int) Option {
	return func(c *Mysql) {
		c.maxIdle = size
	}
}

// MaxTimeout -.
func MaxTimeout(timeout int) Option {
	return func(c *Mysql) {
		c.maxTimeout = time.Duration(timeout) * time.Second
	}
}

// MultiStatements -.
func MultiStatements(status bool) Option {
	return func(c *Mysql) {
		c.multiStatements = status
	}
}
