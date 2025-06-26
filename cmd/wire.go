//go:build wireinject
// +build wireinject

package cmd

import (
	"context"
	"github.com/google/wire"
	"github.com/webitel/ai_bots/config"
	"github.com/webitel/ai_bots/internal/handler"
	"github.com/webitel/ai_bots/internal/service"
	"github.com/webitel/ai_bots/internal/store"
)

var wireAppResourceSet = wire.NewSet(
	log, grpcSrv, setupCluster, newFlow, setupSql,
)

var wireAppHandlersSet = wire.NewSet(
	store.NewProviderCredentialsStore,
	service.NewVoice, wire.Bind(new(service.ProviderCredentialsStore), new(*store.ProviderCredentials)),
	handler.NewVoice, wire.Bind(new(handler.VoiceService), new(*service.VoiceService)),
)

func initAppResources(context.Context, *config.Config) (*resources, func(), error) {
	wire.Build(wireAppResourceSet, wire.Struct(new(resources),
		"log", "store", "grpcSrv", "cluster", "flow"))
	return &resources{}, nil, nil
}

func initAppHandlers(context.Context, *resources) (*handlers, error) {
	wire.Build(wireAppHandlersSet,
		wire.FieldsOf(new(*resources), "log", "store", "flow", "grpcSrv"),
		wire.Struct(new(handlers), "voice"),
	)

	return &handlers{}, nil
}
