package config

import (
	"github.com/rabbitmq/amqp091-go"
	__ "github.com/yuhang-jieke/exam3/proto"
	"gorm.io/gorm"
)

var (
	GoodsClient __.EcommerceServiceClient
	DB          *gorm.DB
	RabbitMQCh  *amqp091.Channel
)
