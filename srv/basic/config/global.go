package config

import (
	"os"

	"github.com/hashicorp/consul/api"
	"github.com/nacos-group/nacos-sdk-go/v2/clients/config_client"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	GlobalConf      *AppConfig
	DB              *gorm.DB
	Rdb             *redis.Client
	NacosClient     config_client.IConfigClient
	NacosConfig     string
	ConsulClient    *api.Client
	ConsulService   *api.AgentServiceRegistration
	RabbitMQConn    *amqp091.Connection
	RabbitMQCh      *amqp091.Channel
	LogFile         *os.File
	PaymentCallback interface{} // 支付回调处理器，类型在具体使用时断言
)
