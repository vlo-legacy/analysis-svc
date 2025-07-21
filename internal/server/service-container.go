package server

import (
	common_interface "server/internal/server/common/interface"
	"server/internal/server/service/kafka"
	"sync"
)

type ServiceContainer struct {
	app          common_interface.IApp
	kafkaService common_interface.IKafkaService

	kafkaOnce sync.Once
}

func (app *ServerApp) NewServiceContainer() common_interface.IServiceContainer {
	return &ServiceContainer{
		app: app,
	}
}

func (sc *ServiceContainer) GetKafkaService() common_interface.IKafkaService {
	sc.kafkaOnce.Do(func() {
		sc.kafkaService = kafka.NewKafkaService(sc.app)
	})
	return sc.kafkaService
}

// Add cleanup method to close all connections
func (s *ServiceContainer) Cleanup() {
	// Close Kafka service
	if s.kafkaService != nil {
		s.kafkaService.Close()
	}

}
