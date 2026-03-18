package inits

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hashicorp/consul/api"
	"github.com/yuhang-jieke/exam3/srv/basic/config"
)

var consulHealthCtx context.Context
var consulHealthCancel context.CancelFunc

func ConsulInit() {
	conf := config.GlobalConf.Consul

	// 创建 Consul 客户端配置
	consulConfig := api.DefaultConfig()
	consulConfig.Address = conf.Address
	consulConfig.Scheme = conf.Scheme
	if conf.Token != "" {
		consulConfig.Token = conf.Token
	}

	// 创建 Consul 客户端
	client, err := api.NewClient(consulConfig)
	if err != nil {
		log.Fatalf("Consul客户端创建失败: %v", err)
	}

	config.ConsulClient = client

	// 服务ID：如果配置为空则使用服务名
	serviceID := conf.ServiceID
	if serviceID == "" {
		serviceID = conf.ServiceName
	}

	// 服务地址：如果配置为空则使用本机IP
	serviceAddr := conf.ServiceAddress
	if serviceAddr == "" {
		serviceAddr = "127.0.0.1"
	}

	// 创建服务注册信息
	registration := &api.AgentServiceRegistration{
		ID:      serviceID,
		Name:    conf.ServiceName,
		Port:    conf.ServicePort,
		Address: serviceAddr,
		Tags:    conf.Tags,
		Meta:    conf.Meta,
		Check: &api.AgentServiceCheck{
			TTL:                            conf.TTL,
			Timeout:                        conf.CheckTimeout,
			DeregisterCriticalServiceAfter: conf.DeregisterAfter,
		},
	}

	// 注册服务
	err = client.Agent().ServiceRegister(registration)
	if err != nil {
		log.Fatalf("Consul服务注册失败: %v", err)
	}

	config.ConsulService = registration
	fmt.Printf("Consul服务注册成功: %s (ID: %s, Port: %d)\n", conf.ServiceName, serviceID, conf.ServicePort)

	// 启动 TTL 健康检查
	consulHealthCtx, consulHealthCancel = context.WithCancel(context.Background())
	go startTTLHealthCheck(serviceID)

	// 监听终止信号，自动注销服务
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		ConsulDeregister()
		os.Exit(0)
	}()
}

// startTTLHealthCheck 启动 TTL 健康检查，每10秒检查一次
func startTTLHealthCheck(serviceID string) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	checkID := "service:" + serviceID

	for {
		select {
		case <-consulHealthCtx.Done():
			return
		case <-ticker.C:
			err := config.ConsulClient.Agent().UpdateTTL(checkID, "healthy", "pass")
			if err != nil {
				log.Printf("Consul TTL健康检查失败: %v", err)
			}
		}
	}
}

// ConsulDeregister 注销服务
func ConsulDeregister() {
	// 停止健康检查
	if consulHealthCancel != nil {
		consulHealthCancel()
	}

	if config.ConsulClient == nil {
		return
	}

	serviceID := config.GlobalConf.Consul.ServiceID
	if serviceID == "" {
		serviceID = config.GlobalConf.Consul.ServiceName
	}

	err := config.ConsulClient.Agent().ServiceDeregister(serviceID)
	if err != nil {
		log.Printf("Consul服务注销失败: %v", err)
		return
	}

	fmt.Printf("Consul服务注销成功: %s\n", serviceID)
}
