package inits

import (
	"fmt"

	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

func NacosInit() {
	conf := config.GlobalConf.Nacos

	// 创建服务端配置
	serverConfigs := []constant.ServerConfig{
		{
			IpAddr: conf.Addr,
			Port:   uint64(conf.Prot),
		},
	}

	// 创建客户端配置
	clientConfig := constant.ClientConfig{
		NamespaceId:         conf.Namespace,
		TimeoutMs:           5000,
		NotLoadCacheAtStart: true,
	}

	// 创建配置客户端
	client, err := clients.CreateConfigClient(map[string]interface{}{
		"serverConfigs": serverConfigs,
		"clientConfig":  clientConfig,
	})
	if err != nil {
		panic(fmt.Sprintf("Nacos客户端创建失败: %v", err))
	}

	config.NacosClient = client

	// 从Nacos获取配置
	content, err := config.NacosClient.GetConfig(vo.ConfigParam{
		DataId: conf.DataId,
		Group:  conf.Group,
	})
	if err != nil {
		panic(fmt.Sprintf("Nacos配置获取失败: %v", err))
	}

	config.NacosConfig = content
	fmt.Printf("Nacos连接成功，配置内容: %s\n", content)
}
