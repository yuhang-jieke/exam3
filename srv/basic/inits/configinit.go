package inits

import (
	"log"

	"github.com/spf13/viper"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

func ConfigInit() {
	viper.SetConfigFile("C:\\Users\\ZhuanZ\\Desktop\\upload\\exam3\\dev.yaml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}

	config.GlobalConf = &config.AppConfig{}
	if err := viper.Unmarshal(config.GlobalConf); err != nil {
		log.Fatalf("解析配置文件失败: %v", err)
	}

	log.Println("[ConfigInit] ✅ 配置加载成功")
	log.Printf("[ConfigInit] RabbitMQ: Host=%s, Port=%d, User=%s, VHost=%s",
		config.GlobalConf.RabbitMQ.Host,
		config.GlobalConf.RabbitMQ.Port,
		config.GlobalConf.RabbitMQ.User,
		config.GlobalConf.RabbitMQ.VHost)
}
