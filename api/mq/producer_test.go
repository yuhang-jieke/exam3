package mq

import (
	"testing"
	"upload/api/basic/config"

	"github.com/rabbitmq/amqp091-go"
)

func TestPublishOrder(t *testing.T) {
	conn, err := amqp091.Dial("amqp://rabbitmq:rabbitmq@115.190.57.118:5672/yuhang")
	if err != nil {
		t.Fatalf("RabbitMQ连接失败: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("通道创建失败: %v", err)
	}
	config.RabbitMQCh = ch

	orderCode := "test_api_order_001"
	err = PublishOrder(orderCode)
	if err != nil {
		t.Errorf("发布消息失败: %v", err)
	}
}
