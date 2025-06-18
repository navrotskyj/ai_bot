package flow

import (
	"context"
	"github.com/webitel/ai_bots/gen/workflow"
	"github.com/webitel/wlog"
	"sync"
)

const (
	serviceName = "workflow"
)

type Manager struct {
	startOnce  sync.Once
	consulAddr string

	cli *Client[workflow.FlowServiceClient]
}

func New(consulAddr string) *Manager {
	fm := &Manager{
		consulAddr: consulAddr,
	}

	return fm
}

func (f *Manager) Api() workflow.FlowServiceClient {
	return f.cli.Api
}

func (f *Manager) WithConnection(ctx context.Context, connection string) context.Context {
	return f.cli.StaticHost(ctx, connection)
}

func (f *Manager) Start() error {
	wlog.Debug("starting flow manager service")
	var err error

	f.startOnce.Do(func() {
		f.cli, err = NewClient(f.consulAddr, serviceName, workflow.NewFlowServiceClient)
		if err != nil {
			return
		}
	})
	return err
}

func (f *Manager) Stop() {
	if f.cli != nil {
		_ = f.cli.Close()
	}
}
