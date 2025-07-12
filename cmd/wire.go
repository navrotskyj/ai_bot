//go:build wireinject
// +build wireinject

package cmd

import (
	"context"
	"github.com/google/wire"
	"github.com/webitel/ai_bots/config"
	"github.com/webitel/ai_bots/internal/handler"
	"github.com/webitel/ai_bots/internal/providers"
	"github.com/webitel/ai_bots/internal/providers/gemini"
	"github.com/webitel/ai_bots/internal/service"
	"github.com/webitel/ai_bots/internal/store"
)

var wireAppResourceSet = wire.NewSet(
	log, grpcSrv, setupCluster, newFlow, setupSql, newDataEncrypter,
)

func provideProviderList(gemini *gemini.Provider /*, openai *openai.Provider */) []providers.Provider {
	return []providers.Provider{gemini /*, openai */}
}

var wireAppHandlersSet = wire.NewSet(
	store.NewProviderCredentialsStore,
	store.NewSessionLogStore,
	store.NewClientStore,
	store.NewEmbeddingStore,

	gemini.New,
	wire.Bind(new(providers.Provider), new(*gemini.Provider)),
	provideProviderList,
	providers.NewProviderManager,

	service.NewEmbedding, wire.Bind(new(service.EmbeddingStore), new(*store.EmbeddingStore)),
	service.NewSessionLog, wire.Bind(new(service.SessionLogStore), new(*store.SessionLogStore)),
	service.NewClient, wire.Bind(new(service.ProviderCredentialsStore), new(*store.ProviderCredentials)), wire.Bind(new(service.ClientStore), new(*store.ClientStore)),
	service.NewConverse,

	handler.NewEmbedding, wire.Bind(new(handler.EmbeddingService), new(*service.EmbeddingService)),
	handler.NewConverse, wire.Bind(new(handler.ConverseService), new(*service.ConverseService)),
)

func initAppResources(context.Context, *config.Config) (*resources, func(), error) {
	wire.Build(wireAppResourceSet, wire.Struct(new(resources),
		"log", "store", "grpcSrv", "cluster", "flow", "dataEncrypter"))

	return &resources{}, nil, nil
}

func initAppHandlers(context.Context, *resources) (*handlers, error) {
	wire.Build(wireAppHandlersSet,
		wire.FieldsOf(new(*resources), "log", "store", "flow", "grpcSrv", "dataEncrypter"),
		wire.Struct(new(handlers), "converse", "embed"),
	)

	return &handlers{}, nil
}
