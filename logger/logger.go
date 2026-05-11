package logger

import (
	"io"
	"os"
	"path"
	"strings"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	*zerolog.Logger
}

type Config struct {
	Level      string
	Console    bool
	File       bool
	Json       bool
	Directory  string
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
}

func New(config Config) *Logger {
	var (
		logWriters []io.Writer
		logLevel   zerolog.Level
	)

	if config.Console && !config.Json {
		logWriters = append(logWriters, zerolog.ConsoleWriter{Out: os.Stderr})
	} else if config.Console && config.Json {
		logWriters = append(logWriters, os.Stdout)
	}

	if config.File {
		logWriters = append(logWriters, NewLogRoller(&config))
	}

	switch strings.ToLower(config.Level) {
	case "panic":
		logLevel = zerolog.PanicLevel
	case "error":
		logLevel = zerolog.ErrorLevel
	case "warn":
		logLevel = zerolog.WarnLevel
	case "info":
		logLevel = zerolog.InfoLevel
	case "debug":
		logLevel = zerolog.DebugLevel
	case "trace":
		logLevel = zerolog.TraceLevel
	default:
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)

	mw := io.MultiWriter(logWriters...)

	logger := zerolog.New(mw).With().Timestamp().Logger()

	logger.Info().
		Bool("file", config.File).
		Bool("json", config.Json).
		Str("dir", config.Directory).
		Str("fileName", config.Filename).
		Int("maxSize", config.MaxSize).
		Int("maxBackups", config.MaxBackups).
		Int("maxAge", config.MaxAge).
		Msg("Logger Configured")

	return &Logger{
		Logger: &logger,
	}
}

func NewLogRoller(config *Config) io.Writer {
	return &lumberjack.Logger{
		Filename:   path.Join(config.Directory, config.Filename),
		MaxBackups: config.MaxBackups,
		MaxSize:    config.MaxSize,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	}
}
