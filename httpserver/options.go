package httpserver

import (
	"net"
	"time"
)

type Option func(*HttpServer)

func Addr(host, port string) Option {
	return func(s *HttpServer) {
		s.Server.Addr = net.JoinHostPort(host, port)
	}
}

func ReadTimeout(timeout int) Option {
	return func(s *HttpServer) {
		s.Server.ReadTimeout = time.Duration(timeout) * time.Second
	}
}

func WriteTimeout(timeout int) Option {
	return func(s *HttpServer) {
		s.Server.WriteTimeout = time.Duration(timeout) * time.Second
	}
}

func ShutdownTimeout(timeout int) Option {
	return func(s *HttpServer) {
		s.shutdownTimeout = time.Duration(timeout) * time.Second
	}
}
