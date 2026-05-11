package mysql

import (
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

const (
	_defaultMaxAttempts     = 10
	_defaultMaxOpen         = 1
	_defaultMaxIdle         = 1
	_defaultMaxTimeout      = time.Second
	_defaultMultiStatements = true
)

type Mysql struct {
	maxAttempts     int
	maxOpen         int
	maxIdle         int
	maxTimeout      time.Duration
	multiStatements bool

	Conn   *sqlx.DB
	Config *MysqlConfig
}

type MysqlConfig struct {
	Host   string `mapstructure:"host"`
	Port   string `mapstructure:"port"`
	Socket string `mapstructure:"socket"`
	User   string `mapstructure:"user"`
	Pass   string `mapstructure:"pass"`
	DB     string `mapstructure:"db"`
	URI    string `mapstructure:"uri"`
}

func New(config *MysqlConfig, opts ...Option) (*Mysql, error) {
	var err error

	obj := &Mysql{
		maxAttempts:     _defaultMaxAttempts,
		maxOpen:         _defaultMaxOpen,
		maxIdle:         _defaultMaxIdle,
		maxTimeout:      _defaultMaxTimeout,
		multiStatements: _defaultMultiStatements,
		Config:          config,
	}

	// Custom Options
	for _, opt := range opts {
		opt(obj)
	}

	// Set Socket URI
	uriSocket := fmt.Sprintf("tcp(%s:%s)", config.Host, config.Port)
	if config.Socket == "unix" {
		uriSocket = fmt.Sprintf("unix(%s)", config.Host)
	}

	// Set Connection URI
	obj.Config.URI = fmt.Sprintf("%s:%s@%s/%s?parseTime=true&loc=%s",
		config.User,
		config.Pass,
		uriSocket,
		config.DB,
		"Asia%2FJakarta",
	)

	if obj.multiStatements {
		obj.Config.URI = fmt.Sprintf("%s&multiStatements=true", obj.Config.URI)
	}

	for obj.maxAttempts > 0 {
		obj.Conn, _ = sqlx.Open("mysql", obj.Config.URI)

		err = obj.Conn.Ping()
		if err == nil {
			break
		}

		log.Printf("Failed to connect to database, attempts left: %d", obj.maxAttempts)

		time.Sleep(obj.maxTimeout)

		obj.maxAttempts--
	}
	if err != nil {
		return nil, err
	}

	obj.Conn.SetConnMaxIdleTime(obj.maxTimeout)
	obj.Conn.SetMaxOpenConns(obj.maxOpen)
	obj.Conn.SetMaxIdleConns(obj.maxIdle)

	return obj, nil
}

func (p *Mysql) Close() {
	if p.Conn != nil {
		p.Conn.Close()
	}
}
