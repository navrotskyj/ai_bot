package flow

import (
	"context"
	"fmt"
	"github.com/webitel/ai_bots/infra/resolver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"io"
	"sync"
)

type clientConn interface {
	grpc.ClientConnInterface
	io.Closer
}

type Client[T any] struct {
	conn clientConn
	Api  T
}

var conns sync.Map

func NewClient[T any](consulTarget string, service string, api func(conn grpc.ClientConnInterface) T) (*Client[T], error) {
	var conn *grpc.ClientConn
	var err error

	dsn := fmt.Sprintf("wbt://%s/%s?wait=15s", consulTarget, service)

	if c, ok := conns.Load(dsn); ok {
		conn = c.(*grpc.ClientConn)
	} else {
		conn, err = grpc.NewClient(dsn,
			grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy": "wbt_round_robin"}`),
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)

		if err != nil {
			return nil, err
		}
		conns.Store(dsn, conn)
	}

	return &Client[T]{
		conn: conn,
		Api:  api(conn),
	}, nil
}

func (c *Client[T]) StaticHost(ctx context.Context, name string) context.Context {
	return StaticHost(ctx, name)
}

func StaticHost(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, resolver.StaticHostKey, resolver.StaticHost{Name: name})
}

func (c *Client[T]) Close() error {
	return c.conn.Close()
}

func (c *Client[T]) Start() error {
	return nil
}
