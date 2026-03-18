package config

type Mysql struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type Redis struct {
	Host     string
	Port     int
	Password string
	Database int
}

type Nacos struct {
	Addr      string
	Prot      int
	Namespace string
	DataId    string
	Group     string
}

type RabbitMQ struct {
	Host     string
	Port     int
	User     string
	Password string
	VHost    string
}
type AliPay struct {
	PrivateKey string `mapstructure:"PrivateKey"`
	AppId      string `mapstructure:"AppId"`
	NotifyURL  string `mapstructure:"NotifyURL"`
	ReturnURL  string `mapstructure:"ReturnURL"`
}
type Consul struct {
	Address         string            `mapstructure:"address"`
	Token           string            `mapstructure:"token"`
	Scheme          string            `mapstructure:"scheme"`
	ServiceName     string            `mapstructure:"service_name"`
	ServiceID       string            `mapstructure:"service_id"`
	ServicePort     int               `mapstructure:"service_port"`
	ServiceAddress  string            `mapstructure:"service_addr"`
	TTL             string            `mapstructure:"ttl"`
	CheckTimeout    string            `mapstructure:"check_timeout"`
	DeregisterAfter string            `mapstructure:"deregister_after"`
	Tags            []string          `mapstructure:"tags"`
	Meta            map[string]string `mapstructure:"meta"`
}
type AppConfig struct {
	Mysql
	Redis
	Nacos
	Consul
	AliPay
	RabbitMQ
}
