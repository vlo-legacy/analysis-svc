package server

import (
	common_interface "server/internal/server/common/interface"
)

type ServiceContainer struct {
	KafkaService common_interface.IKafkaService
}

func (sc *ServiceContainer) GetKafkaService() common_interface.IKafkaService {
	return sc.KafkaService
}
