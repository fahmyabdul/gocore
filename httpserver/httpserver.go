package httpserver

import (
	"context"
	"net/http"
	"time"
)

const (
	_defaultAddr            = ":5000"
	_defaultReadTimeout     = 5 * time.Second
	_defaultWriteTimeout    = 5 * time.Second
	_defaultShutdownTimeout = 10 * time.Second
)

type HttpServer struct {
	Server          *http.Server
	shutdownTimeout time.Duration
}

func New(handler http.Handler, opts ...Option) *HttpServer {
	httpServer := http.Server{
		Handler:      handler,
		ReadTimeout:  _defaultReadTimeout,
		WriteTimeout: _defaultWriteTimeout,
		Addr:         _defaultAddr,
	}

	s := HttpServer{
		Server:          &httpServer,
		shutdownTimeout: _defaultShutdownTimeout,
	}

	for _, opt := range opts {
		opt(&s)
	}

	return &s
}

func (s *HttpServer) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	return s.Server.Shutdown(ctx)
}
