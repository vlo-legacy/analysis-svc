package common_interface

import (
	"github.com/segmentio/kafka-go"
)

type MessageHandlerFunc func(message kafka.Message)

type IKafkaService interface {
	WriteMessage(message string, topic string) error
	RegisterConsumer(topic string, groupID string, handler MessageHandlerFunc)
}
