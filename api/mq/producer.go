package mq

import (
	"context"
	"log"

	"github.com/rabbitmq/amqp091-go"
	"github.com/yuhang-jieke/exam3/api/basic/config"
)

func PublishOrder(orderCode string) error {
	err := config.RabbitMQCh.PublishWithContext(
		context.Background(), "", "order_queue", false, false,
		amqp091.Publishing{
			ContentType:  "text/plain",
			Body:         []byte(orderCode),
			DeliveryMode: amqp091.Persistent,
		},
	)
	if err != nil {
		log.Printf("[入队失败] %v", err)
		return err
	}
	log.Printf("[入队成功] 订单号: %s", orderCode)
	return nil
}
