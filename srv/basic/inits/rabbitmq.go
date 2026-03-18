package inits

import (
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

func RabbitMQInit() {
	conf := config.GlobalConf.RabbitMQ

	// 打印配置信息，确认配置已加载
	log.Printf("[RabbitMQInit] 配置信息: Host=%s, Port=%d, User=%s, VHost=%s",
		conf.Host, conf.Port, conf.User, conf.VHost)

	// 构建连接 URL
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.VHost,
	)

	log.Printf("[RabbitMQInit] 连接URL: %s", url)

	conn, err := amqp091.Dial(url)
	if err != nil {
		log.Fatalf("RabbitMQ连接失败: %v", err)
	}

	config.RabbitMQConn = conn
	log.Println("[RabbitMQInit] RabbitMQ连接成功")

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("RabbitMQ通道创建失败: %v", err)
	}

	config.RabbitMQCh = ch
	log.Println("[RabbitMQInit] RabbitMQ通道创建成功")

	// 启动时声明订单队列
	queue, err := ch.QueueDeclare(
		"order_queue", // 队列名
		true,          // 持久化
		false,         // 不自动删除
		false,         // 非独占
		false,         // 不等待
		nil,           // 额外参数
	)
	if err != nil {
		log.Fatalf("声明订单队列失败: %v", err)
	}

	log.Printf("[RabbitMQInit] 队列声明成功: Name=%s, Messages=%d, Consumers=%d",
		queue.Name, queue.Messages, queue.Consumers)
	fmt.Printf("RabbitMQ连接成功: %s:%d, 队列 order_queue 已声明\n", conf.Host, conf.Port)
}

// 关闭连接
func RabbitMQClose() {
	if config.RabbitMQCh != nil {
		config.RabbitMQCh.Close()
	}
	if config.RabbitMQConn != nil {
		config.RabbitMQConn.Close()
	}
	fmt.Println("RabbitMQ连接已关闭")
}
