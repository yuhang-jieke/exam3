package inits

import (
	"flag"
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
	"github.com/spf13/viper"
	"github.com/yuhang-jieke/exam3/api/basic/config"
	"github.com/yuhang-jieke/exam3/api/handler/server"
	__ "github.com/yuhang-jieke/exam3/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var v *viper.Viper

func init() {
	GrpcInit()
	ConfigInit()
	MysqlInit()
	RabbitMQInit()
}

func GrpcInit() {
	flag.Parse()
	conn, err := grpc.NewClient("127.0.0.1:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	config.GoodsClient = __.NewEcommerceServiceClient(conn)
}

func ConfigInit() {
	v = viper.New()
	v.SetConfigFile("C:\\Users\\ZhuanZ\\Desktop\\upload\\exam3\\dev.yaml")
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("读取配置失败: %v", err)
	}
	server.InitAlipay(v.GetString("AliPay.AppId"), v.GetString("AliPay.PrivateKey"))
}

func MysqlInit() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		v.GetString("Mysql.User"),
		v.GetString("Mysql.Password"),
		v.GetString("Mysql.Host"),
		v.GetInt("Mysql.Port"),
		v.GetString("Mysql.Database"),
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("MySQL连接失败: %v", err)
	}
	config.DB = db
}

func RabbitMQInit() {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		v.GetString("RabbitMQ.User"),
		v.GetString("RabbitMQ.Password"),
		v.GetString("RabbitMQ.Host"),
		v.GetInt("RabbitMQ.Port"),
		v.GetString("RabbitMQ.VHost"),
	)
	conn, err := amqp091.Dial(url)
	if err != nil {
		log.Fatalf("RabbitMQ连接失败: %v", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("RabbitMQ通道创建失败: %v", err)
	}
	config.RabbitMQCh = ch
}
