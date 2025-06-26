package server

import (
	common_interface "server/internal/server/common/interface"
	"server/internal/server/service/kafka"
	"sync"
)

type ServiceContainer struct {
	app          common_interface.IApp
	KafkaService common_interface.IKafkaService
	mu           sync.RWMutex
}

func (app *ServerApp) NewServiceContainer() common_interface.IServiceContainer {
	return &ServiceContainer{
		app: app,
	}
}

func (sc *ServiceContainer) GetKafkaService() common_interface.IKafkaService {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.KafkaService == nil {
		sc.KafkaService = kafka.NewKafkaService(sc.app)
	}
	return sc.KafkaService
}
