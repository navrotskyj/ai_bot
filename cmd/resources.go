package cmd

import (
	"context"
	"github.com/webitel/ai_bots/config"
	"github.com/webitel/ai_bots/infra/consul"
	"github.com/webitel/ai_bots/infra/encrypter"
	"github.com/webitel/ai_bots/infra/flow"
	"github.com/webitel/ai_bots/infra/grpc"
	_ "github.com/webitel/ai_bots/infra/resolver"
	"github.com/webitel/ai_bots/infra/sql"
	"github.com/webitel/ai_bots/infra/sql/pgsql"
	"github.com/webitel/ai_bots/internal/handler"
	"github.com/webitel/ai_bots/internal/model"
	"github.com/webitel/wlog"
)

type handlers struct {
	converse *handler.Converse
	embed    *handler.Embedding
}

type resources struct {
	log           *wlog.Logger
	grpcSrv       *grpc.Server
	cluster       *consul.Cluster
	flow          *flow.Manager
	store         sql.Store
	dataEncrypter *encrypter.DataEncrypter
}

func grpcSrv(cfg *config.Config, l *wlog.Logger) (*grpc.Server, func(), error) {
	s, err := grpc.New(cfg.Service.Address, l)
	if err != nil {
		return nil, nil, err
	}
	return s, func() {
		if err := s.Shutdown(); err != nil {
			l.Error(err.Error(), wlog.Err(err))
		}
	}, nil
}

func log(cfg *config.Config) (*wlog.Logger, func(), error) {
	logSettings := cfg.Log

	if !logSettings.Console && !logSettings.Otel && len(logSettings.File) == 0 {
		logSettings.Console = true
	}

	logConfig := &wlog.LoggerConfiguration{
		EnableConsole: logSettings.Console,
		ConsoleJson:   false,
		ConsoleLevel:  logSettings.Lvl,
	}

	if logSettings.File != "" {
		logConfig.FileLocation = logSettings.File
		logConfig.EnableFile = true
		logConfig.FileJson = true
		logConfig.FileLevel = logSettings.Lvl
	}
	l := wlog.NewLogger(logConfig)
	wlog.RedirectStdLog(l)
	wlog.InitGlobalLogger(l)

	exit := func() {

	}

	return l, exit, nil
}

func setupCluster(cfg *config.Config, srv *grpc.Server, l *wlog.Logger) (*consul.Cluster, func(), error) {
	c := consul.NewCluster(model.ServiceName, cfg.Service.Consul, l)
	host := srv.Host()
	err := c.Start(cfg.Service.Id, host, srv.Port())

	if err != nil {
		return nil, nil, err
	}
	return c, func() {
		c.Stop()
	}, nil

}

func newFlow(cfg *config.Config) (*flow.Manager, func(), error) {
	m := flow.New(cfg.Service.Consul)

	err := m.Start()
	if err != nil {
		return nil, nil, err
	}

	return m, func() {
		m.Stop()
	}, nil
}

func setupSql(ctx context.Context, log *wlog.Logger, cfg *config.Config) (sql.Store, func(), error) {
	s, err := pgsql.New(ctx, cfg.SqlSettings.DSN, log)
	if err != nil {
		return nil, nil, err
	}

	return s, func() {
		err = s.Close()
		if err != nil {
			wlog.Error(err.Error(), wlog.Err(err))
		}
	}, nil
}

func newDataEncrypter(cfg *config.Config) (*encrypter.DataEncrypter, func(), error) {
	de, err := encrypter.New([]byte(cfg.Service.SecretKey))
	if err != nil {
		return nil, nil, err
	}
	cfg.Service.SecretKey = ""
	return de, func() {

	}, nil
}
