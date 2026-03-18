package inits

func init() {
	ConfigInit()
	LogInit()
	NacosInit()
	MysqlInit()
	RedisInit()
	RabbitMQInit()
	ConsulInit()
	// OrderConsumerInit() // 消费者已独立运行，不再在主服务中启动
}
