package consul

import (
	"fmt"
	"github.com/webitel/wlog"
	"time"
)

const serviceTTL = time.Second * 30
const deregisterTTL = time.Second * 60
const reconnectDuration = time.Second * 10

type Cluster struct {
	consulAddr string
	name       string
	discovery  *Consul
	log        *wlog.Logger
}

func NewCluster(name string, consulAddr string, log *wlog.Logger) *Cluster {
	return &Cluster{
		name:       name,
		consulAddr: consulAddr,
		log:        log.With(wlog.String("scope", "consul")),
	}
}

func (c *Cluster) Start(serviceId string, host string, port int) error {
	sd, err := NewConsul(serviceId, host, c.log, func() error {
		return nil
	})
	if err != nil {
		return err
	}
	c.discovery = sd
	reconnectCount := 0

	for {
		err = sd.RegisterService(Config{
			Name:            c.name,
			Address:         host,
			Port:            port,
			TTL:             serviceTTL,
			CriticalTTL:     deregisterTTL,
			Tags:            nil,
			ConsulAgentAddr: c.consulAddr,
		})

		if err != nil {
			reconnectCount++
			if reconnectCount >= 10 {
				return err
			}
			c.log.Error(fmt.Sprintf("waiting consul, reconnect after %v", reconnectDuration),
				wlog.Err(err))
			time.Sleep(reconnectDuration)
		} else {
			break
		}
	}

	return err
}

func (c *Cluster) Stop() {
	c.discovery.Shutdown()
}
