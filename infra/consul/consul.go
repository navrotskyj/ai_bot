package consul

import (
	"errors"
	"fmt"
	"github.com/hashicorp/consul/api"
	"github.com/webitel/wlog"
	"net/http"
	"time"
)

type Consul struct {
	id      string
	cli     *api.Client
	agent   *api.Agent
	stop    chan struct{}
	check   CheckFunction
	checkId string
	ready   bool
	ttl     time.Duration
	as      *api.AgentServiceRegistration
}

type CheckFunction func() (bool, error)

func NewConsul(id, addr string, check CheckFunction) (*Consul, error) {
	conf := api.DefaultConfig()
	conf.Address = addr

	cli, err := api.NewClient(conf)

	if err != nil {
		return nil, err
	}

	c := &Consul{
		id:    id,
		cli:   cli,
		agent: cli.Agent(),
		stop:  make(chan struct{}),
		check: check,
	}

	return c, nil
}

func (c *Consul) RegisterService(name string, pubHost string, pubPort int, ttl, criticalTtl time.Duration) error {

	c.ttl = ttl
	c.id = fmt.Sprintf("%s-%s", name, c.id)
	c.as = &api.AgentServiceRegistration{
		Name:    name,
		ID:      c.id,
		Tags:    []string{c.id},
		Address: pubHost,
		Port:    pubPort,
		Check: &api.AgentServiceCheck{
			DeregisterCriticalServiceAfter: criticalTtl.String(),
			TTL:                            c.ttl.String(),
			CheckID:                        c.id,
		},
	}

	return c.register(c.as)
}

func (c *Consul) register(as *api.AgentServiceRegistration) error {
	var err error
	if err = c.agent.ServiceRegister(as); err != nil {
		return err
	}

	var checks map[string]*api.AgentCheck
	if checks, err = c.agent.Checks(); err != nil {
		return err
	}

	var serviceCheck *api.AgentCheck
	for _, check := range checks {
		if check.ServiceID == c.id {
			serviceCheck = check
		}
	}

	if serviceCheck == nil {
		return errors.New("serviceCheck is null")
	}
	c.checkId = serviceCheck.CheckID
	c.update(as)

	wlog.Info(fmt.Sprintf("started consul service id: %s", c.id))

	go c.updateTTL(c.ttl/2, as)

	return nil
}

func (c *Consul) update(as *api.AgentServiceRegistration) {
	ok, err := c.check()

	if !ok {
		s := "service not ready"
		if err != nil {
			s = err.Error()
		}

		if agentErr := c.agent.FailTTL(c.checkId, s); agentErr != nil {
			c.handlePassTTLError(agentErr, as)
		}
		c.ready = false
	} else {
		if agentErr := c.agent.PassTTL(c.checkId, "ready..."); agentErr != nil {
			c.handlePassTTLError(agentErr, as)
		} else {
			c.ready = true
		}
	}
}

func (c *Consul) handlePassTTLError(err error, as *api.AgentServiceRegistration) {
	var wrapErr api.StatusError
	switch {
	case errors.As(err, &wrapErr):
		if wrapErr.Code == http.StatusInternalServerError {
			// reconnect ?
			wlog.Info(fmt.Sprintf("reconnect consul service id: %s", c.id))
			if e := c.register(as); e != nil {
				wlog.Error(fmt.Sprintf("reconnect consul service %s error: %s", c.id, e.Error()))
			}
		}
	default:
		wlog.Error(err.Error())
	}
}

func (c *Consul) updateTTL(ttl time.Duration, as *api.AgentServiceRegistration) {
	defer wlog.Info("stopped consul checker")

	ticker := time.NewTicker(ttl / 2)
	for {
		select {
		case <-c.stop:
			return
		case <-ticker.C:
			c.update(as)
		}
	}
}

func (c *Consul) Shutdown() {
	close(c.stop)
	_ = c.agent.ServiceDeregister(c.id)
}
