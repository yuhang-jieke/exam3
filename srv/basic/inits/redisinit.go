package inits

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

var ctx = context.Background()

func RedisInit() {
	conf := config.GlobalConf.Redis
	Addr := fmt.Sprintf("%s:%d", conf.Host, conf.Port)
	config.Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: conf.Password,
		DB:       conf.Database,
	})

	err := config.Rdb.Ping(ctx).Err()
	if err != nil {
		panic("redis连接失败")
	}

	fmt.Println("redis连接成功")
}
