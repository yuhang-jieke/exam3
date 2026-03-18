package main

import (
	"context"
	"log"

	"github.com/yuhang-jieke/exam3/srv/basic/config"
	"github.com/yuhang-jieke/exam3/srv/basic/inits"
	"github.com/yuhang-jieke/exam3/srv/model"
)

func main() {
	inits.ConfigInit()
	inits.MysqlInit()
	inits.RedisInit()
	inits.RabbitMQInit()

	log.Println("[消费者] 启动...")

	msgs, _ := config.RabbitMQCh.Consume("order_queue", "", false, false, false, false, nil)

	for msg := range msgs {
		orderCode := string(msg.Body)
		log.Printf("[收到] 订单号: %s", orderCode)

		ctx := context.Background()
		key := "order:processed:" + orderCode
		ok, _ := config.Rdb.SetNX(ctx, key, 1, 0).Result()
		if !ok {
			log.Printf("[重复] 订单已处理: %s", orderCode)
			msg.Ack(false)
			continue
		}

		var order model.Order
		if err := order.FindByOrderCode(config.DB, orderCode); err != nil {
			log.Printf("[失败] 订单不存在: %s", orderCode)
			config.Rdb.Del(ctx, key)
			msg.Ack(false)
			continue
		}

		goods := model.Goods{}
		var lastErr error
		for i := 0; i < 3; i++ {
			if err := goods.UploadGoods(config.DB, int64(order.GoodsId), int64(order.Num)); err == nil {
				lastErr = nil
				break
			} else {
				lastErr = err
				log.Printf("[重试%d] 扣减失败: %v", i+1, err)
			}
		}

		if lastErr != nil {
			log.Printf("[失败] 库存扣减失败: %s, 原因: %v", orderCode, lastErr)
			config.Rdb.Del(ctx, key)
			msg.Nack(false, true)
			continue
		}

		order.UpdateStatus(config.DB, orderCode, 1)
		msg.Ack(false)
		log.Printf("[成功] 订单: %s", orderCode)
	}
}
