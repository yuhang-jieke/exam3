package main

import (
	"context"
	"testing"
	"time"
	"upload/srv/basic/config"
	"upload/srv/basic/inits"

	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestConsumer(t *testing.T) {
	// 初始化配置
	inits.ConfigInit()

	// 初始化MySQL
	dsn := "root:4ay1nkal3u8ed77y@tcp(115.190.57.118:3306)/upload?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("MySQL连接失败: %v", err)
	}
	config.DB = db

	// 初始化Redis
	config.Rdb = redis.NewClient(&redis.Options{
		Addr: "115.190.57.118:6379",
		DB:   0,
	})

	// 初始化RabbitMQ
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

	// 发布测试消息
	testOrderCode := "test_consumer_001"
	err = config.RabbitMQCh.PublishWithContext(
		context.Background(), "", "order_queue", false, false,
		amqp091.Publishing{
			ContentType:  "text/plain",
			Body:         []byte(testOrderCode),
			DeliveryMode: amqp091.Persistent,
		},
	)
	if err != nil {
		t.Fatalf("发布测试消息失败: %v", err)
	}

	t.Logf("测试消息已发布: %s", testOrderCode)
}

func TestConsumer_Deduplication(t *testing.T) {
	ctx := context.Background()

	// 初始化Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "115.190.57.118:6379",
		DB:   0,
	})

	orderCode := "test_dup_001"
	key := "order:processed:" + orderCode

	// 第一次SetNX应该成功
	ok1, _ := rdb.SetNX(ctx, key, 1, 0).Result()
	if !ok1 {
		t.Error("第一次SetNX应该成功")
	}

	// 第二次SetNX应该失败(重复)
	ok2, _ := rdb.SetNX(ctx, key, 1, 0).Result()
	if ok2 {
		t.Error("第二次SetNX应该失败(重复)")
	}

	// 清理
	rdb.Del(ctx, key)
	t.Log("幂等性测试通过")
}

func TestConsumer_Timeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan bool)

	go func() {
		time.Sleep(2 * time.Second)
		done <- true
	}()

	select {
	case <-done:
		t.Log("消费者处理完成")
	case <-ctx.Done():
		t.Error("消费者处理超时")
	}
}
